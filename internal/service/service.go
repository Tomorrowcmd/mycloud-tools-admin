package service

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"mycloud-tools-admin/internal/config"
	"mycloud-tools-admin/internal/resp"
	"mycloud-tools-admin/internal/store"
)

// Services 汇集需要访问网络或数据库的业务逻辑，由 handler 调用。
type Services struct {
	Cfg   *config.Config
	Store *store.Store
	// Client 用于请求第三方公共服务（归属地、汇率、RDAP），带统一超时。
	Client *http.Client
}

// New 构造 Services 装配：注入配置与存储，并创建带统一超时、连接复用的 HTTP 客户端。
func New(cfg *config.Config, st *store.Store) *Services {
	transport := &http.Transport{
		// 建连超时 5 秒、保活 15 秒，避免慢上游长时间占用连接
		DialContext:           (&net.Dialer{Timeout: 5 * time.Second, KeepAlive: 15 * time.Second}).DialContext,
		TLSHandshakeTimeout:   cfg.UpstreamTimeout,
		ResponseHeaderTimeout: cfg.UpstreamTimeout,
		MaxIdleConns:          16,
		IdleConnTimeout:       30 * time.Second,
	}
	return &Services{
		Cfg:   cfg,
		Store: st,
		Client: &http.Client{
			Timeout:   cfg.UpstreamTimeout,
			Transport: transport,
		},
	}
}

// Now 返回配置时区下的当前时间，所有对外输出的时间都基于它。
func (s *Services) Now() time.Time {
	return time.Now().In(s.Cfg.Timezone)
}

// ParseTargetHost 从「域名 / host:port / 带协议的 URL」中提取主机名与端口。
// 未显式给端口时返回 defaultPort。
func ParseTargetHost(input string, defaultPort int) (host string, port int, err error) {
	text := strings.TrimSpace(input)
	if text == "" {
		return "", 0, resp.MissingParam("目标地址")
	}
	if !strings.Contains(text, "://") {
		text = "//" + text
	}
	parsed, parseErr := url.Parse(text)
	if parseErr != nil {
		return "", 0, resp.BadParam("目标地址格式错误：%s", input)
	}
	host = parsed.Hostname()
	if host == "" {
		return "", 0, resp.BadParam("目标地址中未找到主机名：%s", input)
	}
	port = defaultPort
	if parsed.Port() != "" {
		var parsedPort int
		if _, scanErr := fmt.Sscanf(parsed.Port(), "%d", &parsedPort); scanErr != nil || parsedPort <= 0 || parsedPort > 65535 {
			return "", 0, resp.BadParam("端口超出 1-65535：%s", parsed.Port())
		}
		port = parsedPort
	}
	return host, port, nil
}

// NormalizeURL 补全协议，与前端 /^https?:\/\//i 的处理保持一致。
func NormalizeURL(input string) (string, error) {
	text := strings.TrimSpace(input)
	if text == "" {
		return "", resp.MissingParam("目标 URL")
	}
	lower := strings.ToLower(text)
	if !strings.HasPrefix(lower, "http://") && !strings.HasPrefix(lower, "https://") {
		text = "https://" + text
	}
	parsed, err := url.Parse(text)
	if err != nil || parsed.Host == "" {
		return "", resp.BadParam("URL 格式错误：%s", input)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return "", resp.BadParam("仅支持 http / https 协议：%s", parsed.Scheme)
	}
	return text, nil
}

// GuardHost 拦截指向内网、回环与链路本地地址的目标，防止接口被当作 SSRF 跳板。
// 通过 APP_ALLOW_PRIVATE_TARGETS=true 可显式放开（内网调试场景）；
// 代理软件常用的 Fake-IP 网段（198.18.0.0/15）由 APP_ALLOW_FAKE_IP 控制，默认放行。
func (s *Services) GuardHost(ctx context.Context, host string) error {
	if s.Cfg.AllowPrivateTargets {
		return nil
	}
	ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil {
		return resp.BadParam("无法解析目标地址 %s：%v", host, err)
	}
	// 逐一检查所有解析结果，任一落在受限内网即拒绝，防止用多条 A 记录绕过防护
	for _, ip := range ips {
		if s.isBlockedIP(ip.IP) {
			return resp.BadParam(
				"目标 %s 解析到内网地址 %s，服务端默认禁止访问内网目标；如需内网探测请设置 APP_ALLOW_PRIVATE_TARGETS=true",
				host, ip.IP.String(),
			)
		}
	}
	return nil
}

// isBlockedIP 结合运行配置判断目标 IP 是否需要被 SSRF 防护拦截。
func (s *Services) isBlockedIP(ip net.IP) bool {
	if s.Cfg.AllowPrivateTargets {
		return false
	}
	if IsFakeIP(ip) {
		return !s.Cfg.AllowFakeIP
	}
	return isPrivateIP(ip)
}

// IsFakeIP 判断 IP 是否落在 198.18.0.0/15（RFC 2544 基准测试段，现代代理常用作 Fake-IP）。
func IsFakeIP(ip net.IP) bool {
	if ip == nil || fakeIPCIDR == nil {
		return false
	}
	return fakeIPCIDR.Contains(ip)
}

// isPrivateIP 判断 IP 是否属于内网、回环、链路本地等不可公开访问的保留地址。
func isPrivateIP(ip net.IP) bool {
	if ip == nil {
		return false
	}
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() ||
		ip.IsInterfaceLocalMulticast() || ip.IsUnspecified() {
		return true
	}
	// 100.64.0.0/10（运营商级 NAT）与标准库判定未覆盖的保留段
	for _, cidr := range reservedCIDRs {
		if cidr.Contains(ip) {
			return true
		}
	}
	return false
}

// fakeIPCIDR 单独拆分 198.18.0.0/15，由 APP_ALLOW_FAKE_IP 独立控制。
var fakeIPCIDR = func() *net.IPNet {
	_, network, _ := net.ParseCIDR("198.18.0.0/15")
	return network
}()

// reservedCIDRs 标准库判定未覆盖的保留网段：运营商级 NAT、IPv6 唯一本地地址等。
var reservedCIDRs = mustParseCIDRs(
	"0.0.0.0/8",
	"100.64.0.0/10",
	"192.0.0.0/24",
	"fc00::/7",
	"fe80::/10",
)

// mustParseCIDRs 批量解析 CIDR 字面量；此处均为合法常量，解析失败的项会被静默跳过。
func mustParseCIDRs(cidrs ...string) []*net.IPNet {
	out := make([]*net.IPNet, 0, len(cidrs))
	for _, text := range cidrs {
		if _, network, err := net.ParseCIDR(text); err == nil {
			out = append(out, network)
		}
	}
	return out
}

// ClientIP 取调用方的公网 IP：优先反向代理写入的转发头，其次连接地址。
func ClientIP(c *http.Request) string {
	// X-Forwarded-For 取最左侧一跳，即最接近真实客户端的地址
	if forwarded := c.Header.Get("X-Forwarded-For"); forwarded != "" {
		if first, _, found := strings.Cut(forwarded, ","); found {
			return strings.TrimSpace(first)
		}
		return strings.TrimSpace(forwarded)
	}
	if real := c.Header.Get("X-Real-IP"); real != "" {
		return strings.TrimSpace(real)
	}
	host, _, err := net.SplitHostPort(c.RemoteAddr)
	if err != nil {
		return strings.TrimSpace(c.RemoteAddr)
	}
	return host
}
