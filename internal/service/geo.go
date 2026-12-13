package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"mycloud-tools-admin/internal/netx"
	"mycloud-tools-admin/internal/resp"
)

// geoProvider 归属地上游，与前端本地模式使用同一个数据源，保证两种模式口径一致。
const geoProvider = "https://ipwho.is/"

// geoResponse 是 ipwho.is 接口的响应结构；可能缺失的字段用指针区分。
type geoResponse struct {
	Success     *bool  `json:"success"`
	Message     string `json:"message"`
	IP          string `json:"ip"`
	Type        string `json:"type"`
	Country     string `json:"country"`
	CountryCode string `json:"country_code"`
	Region      string `json:"region"`
	RegionCode  string `json:"region_code"`
	City        string `json:"city"`
	Latitude    any    `json:"latitude"`
	Longitude   any    `json:"longitude"`
	Timezone    *struct {
		ID  string `json:"id"`
		UTC string `json:"utc"`
	} `json:"timezone"`
	Connection *struct {
		ASN    any    `json:"asn"`
		Org    string `json:"org"`
		ISP    string `json:"isp"`
		Domain string `json:"domain"`
	} `json:"connection"`
}

// LookupIP 输出 address / info / geo 三段，与前端本地模式同构。
// self 为 true 时使用调用方的公网 IP（取转发头或连接地址），而不是服务端自身的出口 IP。
func (s *Services) LookupIP(ctx context.Context, rawIP string, remote, self bool, callerIP string) (map[string]any, error) {
	target := strings.TrimSpace(rawIP)
	if self {
		target = strings.TrimSpace(callerIP)
		if target == "" {
			return nil, resp.BadParam("无法从请求中识别调用方 IP，请关闭「填入本机公网 IP」后手动填写")
		}
		// 本机开发或反向代理未透传真实 IP 时，调用方地址是内网/回环，
		// 此时改用服务端出口公网 IP，语义才与前端「填入本机公网 IP」一致。
		if parsed := net.ParseIP(stripAddressPrefix(target)); parsed == nil || isPrivateIP(parsed) {
			if public := s.PublicIPv4(ctx); public != "" {
				target = public
			}
		}
	}
	if target == "" {
		return nil, resp.MissingParam("IP 地址")
	}
	// 兼容 http://1.2.3.4:8080/path 这类带协议与端口的写法
	target = stripAddressPrefix(target)

	parsed := net.ParseIP(target)
	if parsed == nil {
		return nil, resp.BadParam("IP 地址格式错误：%s", rawIP)
	}

	address := parsed.String()
	info := resp.NewKV()
	// IPv4 额外给进制转换、反解域名等本地分析；IPv6 则做展开/压缩形式互转
	if v4 := parsed.To4(); v4 != nil {
		analysis, err := netx.AnalyzeIPv4(address)
		if err != nil {
			return nil, err
		}
		address = analysis.Text
		info.Set("地址", analysis.Text)
		info.Set("类别", analysis.ClassName)
		info.Set("作用域", analysis.Scope)
		info.Set("十进制整数", fmt.Sprint(analysis.Int))
		info.Set("十六进制", analysis.Hex)
		info.Set("二进制", analysis.Binary)
		info.Set("八进制", analysis.Octal)
		info.Set("反向解析域名", netx.IPv4ReversePtr(analysis.Parts))
		info.Set("IPv6映射", "::ffff:"+analysis.Text)
	} else {
		full, err := netx.ExpandIPv6(address)
		if err != nil {
			return nil, err
		}
		info.Set("地址", address)
		info.Set("协议族", "IPv6")
		info.Set("类型", netx.IPv6Type(full))
		info.Set("完整形式", full)
		info.Set("压缩形式", netx.CompressIPv6(full))
		info.Set("反向解析域名", netx.IPv6ReversePtr(full))
		info.Set("IPv4映射", ipv4MappedText(parsed))
	}

	geo := resp.NewKV()
	switch {
	case !remote:
		geo.Set("提示", "未开启联网查询，开启后可获取国家、城市、运营商与 ASN")
	case self && callerIP != "" && net.ParseIP(callerIP) != nil && isPrivateIP(net.ParseIP(callerIP)):
		geo.Set("提示", fmt.Sprintf("识别到的调用方地址 %s 属于内网/回环地址（通常是经由 vite 代理访问），无法查询公网归属地", callerIP))
	case isPrivateIP(parsed):
		geo.Set("提示", fmt.Sprintf("%s 是内网/保留地址，公网归属地库中没有对应记录", address))
	default:
		payload, source, err := s.fetchGeo(ctx, address)
		if err != nil {
			geo.Set("提示", "归属地查询失败："+err.Error())
		} else {
			fillGeo(geo, payload, source)
		}
	}

	return map[string]any{"address": address, "info": info, "geo": geo}, nil
}

// fetchGeo 先读 SQLite 缓存，未命中再请求上游并写回，避免重复调用第三方接口。
func (s *Services) fetchGeo(ctx context.Context, address string) (*geoResponse, string, error) {
	// 缓存是否过期由 Store 按 GeoTTL 判定，命中则直接返回，不再请求上游
	if cached, _, ok, err := s.Store.LoadGeoCache(address, s.Cfg.GeoTTL); err == nil && ok {
		var data geoResponse
		if jsonErr := json.Unmarshal(cached, &data); jsonErr == nil {
			return &data, fmt.Sprintf("缓存（%s）", s.Cfg.GeoTTL.String()), nil
		}
	}

	requestCtx, cancel := context.WithTimeout(ctx, s.Cfg.UpstreamTimeout)
	defer cancel()

	endpoint := geoProvider + url.PathEscape(address)
	request, err := http.NewRequestWithContext(requestCtx, "GET", endpoint, nil)
	if err != nil {
		return nil, "", err
	}
	request.Header.Set("Accept", "application/json")
	request.Header.Set("User-Agent", proxyUserAgent)

	response, err := s.Client.Do(request)
	if err != nil {
		return nil, "", err
	}
	defer response.Body.Close()

	payload, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if err != nil {
		return nil, "", err
	}
	if response.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("上游返回 HTTP %d", response.StatusCode)
	}
	var data geoResponse
	if err = json.Unmarshal(payload, &data); err != nil {
		return nil, "", fmt.Errorf("上游返回内容无法解析：%w", err)
	}
	// ipwho.is 对查不到的 IP 返回 200 + success=false，需要显式判断
	if data.Success != nil && !*data.Success {
		return nil, "", fmt.Errorf("%s", orDefault(data.Message, "上游拒绝了该查询"))
	}
	if err = s.Store.SaveGeoCache(address, payload); err != nil {
		// 缓存写失败不影响本次结果
		_ = err
	}
	return &data, "ipwho.is（实时）", nil
}

// fillGeo 把上游归属地数据填入展示 KV，缺失字段统一用 "-" 兜底。
func fillGeo(geo *resp.KV, data *geoResponse, source string) {
	geo.Set("国家/地区", fmt.Sprintf("%s %s", orDefault(data.Country, "-"), data.CountryCode))
	geo.Set("省份/城市", fmt.Sprintf("%s / %s", orDefault(data.Region, "-"), orDefault(data.City, "-")))
	geo.Set("经纬度", fmt.Sprintf("%s, %s", anyText(data.Latitude), anyText(data.Longitude)))
	if data.Timezone != nil {
		geo.Set("时区", orDefault(data.Timezone.ID, "-"))
		if data.Timezone.UTC != "" {
			geo.Set("时区偏移", data.Timezone.UTC)
		}
	} else {
		geo.Set("时区", "-")
	}
	if data.Connection != nil {
		geo.Set("运营商", orDefault(data.Connection.ISP, orDefault(data.Connection.Org, "-")))
		geo.Set("组织", orDefault(data.Connection.Org, "-"))
		geo.Set("ASN", anyText(data.Connection.ASN))
		if data.Connection.Domain != "" {
			geo.Set("所属域名", data.Connection.Domain)
		}
	} else {
		geo.Set("运营商", "-")
		geo.Set("ASN", "-")
	}
	geo.Set("类型", orDefault(data.Type, "-"))
	geo.Set("数据来源", source)
}

// anyText 把上游 JSON 中数值/字符串混杂的字段统一转成展示文本。
func anyText(value any) string {
	switch typed := value.(type) {
	case nil:
		return "-"
	case string:
		return orDefault(typed, "-")
	case float64:
		return strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.6f", typed), "0"), ".")
	default:
		return fmt.Sprint(typed)
	}
}

// stripAddressPrefix 从 URL 或带端口的地址中提取纯 IP，兼容 IPv6 的方括号写法。
func stripAddressPrefix(input string) string {
	text := input
	if index := strings.Index(text, "://"); index >= 0 {
		text = text[index+3:]
	}
	if index := strings.IndexAny(text, "/?#"); index >= 0 {
		text = text[:index]
	}
	host, _, err := net.SplitHostPort(text)
	if err == nil {
		return host
	}
	return strings.Trim(text, "[]")
}

// ipv4MappedText 输出 IPv4 地址的 IPv4 映射 IPv6 形式。
func ipv4MappedText(ip net.IP) string {
	if v4 := ip.To4(); v4 != nil {
		return "::ffff:" + v4.String()
	}
	return "-（非 IPv4 映射地址）"
}

// PublicIPv4 通过公共回显服务获取服务端出口公网 IP，仅用于 health 自检展示。
func (s *Services) PublicIPv4(ctx context.Context) string {
	requestCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	request, err := http.NewRequestWithContext(requestCtx, "GET", "https://api.ipify.org", nil)
	if err != nil {
		return ""
	}
	response, err := s.Client.Do(request)
	if err != nil {
		return ""
	}
	defer response.Body.Close()
	payload, err := io.ReadAll(io.LimitReader(response.Body, 256))
	if err != nil || response.StatusCode != http.StatusOK {
		return ""
	}
	return strings.TrimSpace(string(payload))
}
