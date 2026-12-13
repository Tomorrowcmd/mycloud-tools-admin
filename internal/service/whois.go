package service

import (
	"bufio"
	"bytes"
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

// whois 协议常量：43 端口、超时、单次响应读取上限与 IANA 引导服务器。
const (
	whoisPort       = "43"
	whoisTimeout    = 8 * time.Second
	whoisMaxBytes   = 1 << 20
	ianaWhoisServer = "whois.iana.org"
)

// whoisServers 常用 TLD 的权威 whois 服务器，命中后可少一次 IANA 查询。
var whoisServers = map[string]string{
	"com":    "whois.verisign-grs.com",
	"net":    "whois.verisign-grs.com",
	"org":    "whois.pir.org",
	"info":   "whois.afilias.net",
	"biz":    "whois.biz",
	"me":     "whois.nic.me",
	"io":     "whois.nic.io",
	"co":     "whois.nic.co",
	"dev":    "whois.nic.google",
	"app":    "whois.nic.google",
	"cn":     "whois.cnnic.cn",
	"com.cn": "whois.cnnic.cn",
	"net.cn": "whois.cnnic.cn",
	"org.cn": "whois.cnnic.cn",
	"hk":     "whois.hkirc.hk",
	"tw":     "whois.twnic.net.tw",
	"jp":     "whois.jprs.jp",
	"kr":     "whois.kr",
	"de":     "whois.denic.de",
	"fr":     "whois.nic.fr",
	"nl":     "whois.sidn.nl",
	"uk":     "whois.nic.uk",
	"ru":     "whois.tcinet.ru",
	"br":     "whois.registro.br",
	"in":     "whois.registry.in",
	"sg":     "whois.sgnic.sg",
	"au":     "whois.auda.org.au",
	"top":    "whois.nic.top",
	"xyz":    "whois.nic.xyz",
	"site":   "whois.nic.site",
	"online": "whois.nic.online",
}

// rdapResponse 是 RDAP（RFC 9083）域名查询的响应结构；
// raw 保留原始 JSON，供「查看原始数据」展示。
type rdapResponse struct {
	LDHName     string       `json:"ldhName"`
	Handle      string       `json:"handle"`
	Status      []string     `json:"status"`
	Events      []rdapEvent  `json:"events"`
	Entities    []rdapEntity `json:"entities"`
	Nameservers []rdapNS     `json:"nameservers"`
	SecureDNS   *rdapDNSSEC  `json:"secureDNS"`

	raw []byte
}

// rdapEvent 时间线事件，如注册、到期、最后更新。
type rdapEvent struct {
	EventAction string `json:"eventAction"`
	EventDate   string `json:"eventDate"`
}

// rdapEntity 域名相关实体（注册商、注册人等），通过 Roles 区分角色。
type rdapEntity struct {
	Roles      []string    `json:"roles"`
	Handle     string      `json:"handle"`
	VcardArray []any       `json:"vcardArray"`
	PublicIDs  []rdapPubID `json:"publicIds"`
}

// rdapPubID 实体的公共标识，例如注册商的 IANA ID。
type rdapPubID struct {
	Type       string `json:"type"`
	Identifier string `json:"identifier"`
}

// rdapNS 名称服务器条目。
type rdapNS struct {
	LDHName string `json:"ldhName"`
}

// rdapDNSSEC 表示父域是否对该域启用 DNSSEC 签名。
type rdapDNSSEC struct {
	DelegationSigned bool `json:"delegationSigned"`
}

// Whois 优先走 RDAP（结构化、含时间线），失败时退回 43 端口 whois，覆盖 RDAP 未开放的 TLD。
func (s *Services) Whois(ctx context.Context, domain string, wantRaw bool) (map[string]any, error) {
	parsedDomain, err := netx.ParseDomain(domain)
	if err != nil {
		return nil, err
	}
	name := parsedDomain.Domain
	if name == "" {
		return nil, resp.MissingParam("域名")
	}

	// 输入是 IP 时不适用域名 RDAP，改走各 RIR 的 IP whois 分支
	if parsedDomain.IsIP {
		return s.whoisIP(ctx, name, wantRaw)
	}

	// RDAP 优先：结构化且带时间线；失败（未开放 RDAP 的 TLD 等）再回退 43 端口
	if data, err := s.queryRDAP(ctx, name); err == nil {
		return buildRDAPResult(name, data, wantRaw), nil
	}

	text, server, err := s.queryWhois43(ctx, name)
	if err != nil {
		return nil, resp.Upstream("RDAP 与 43 端口 whois 均查询失败：%v", err)
	}
	return buildWhoisTextResult(name, server, text, wantRaw), nil
}

// queryRDAP 请求 rdap.org 引导服务，由其重定向到对应注册局的 RDAP 端点。
func (s *Services) queryRDAP(ctx context.Context, domain string) (*rdapResponse, error) {
	requestCtx, cancel := context.WithTimeout(ctx, s.Cfg.UpstreamTimeout)
	defer cancel()

	endpoint := "https://rdap.org/domain/" + url.PathEscape(domain)
	request, err := http.NewRequestWithContext(requestCtx, "GET", endpoint, nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("Accept", "application/rdap+json")
	response, err := s.Client.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()

	// 限制响应体大小，防止异常上游返回超大内容
	payload, err := io.ReadAll(io.LimitReader(response.Body, 4<<20))
	if err != nil {
		return nil, err
	}
	if response.StatusCode != 200 {
		return nil, fmt.Errorf("RDAP 返回 %d", response.StatusCode)
	}
	var data rdapResponse
	if err = json.Unmarshal(payload, &data); err != nil {
		return nil, err
	}
	data.raw = payload
	return &data, nil
}

// buildRDAPResult 把 RDAP 结构化数据整理成与 43 端口 whois 同构的 info / events / rawJson。
func buildRDAPResult(domain string, data *rdapResponse, wantRaw bool) map[string]any {
	registrar := rdapRegistrar(data)

	info := resp.NewKV()
	info.Set("域名", orDefault(data.LDHName, domain))
	info.Set("注册商", orDefault(registrar, "（未提供）"))
	info.Set("状态", orDefault(strings.Join(data.Status, ", "), "（未提供）"))
	if data.SecureDNS != nil {
		info.Set("DNSSEC", ternary(data.SecureDNS.DelegationSigned, "已签名", "未签名"))
	} else {
		info.Set("DNSSEC", "（未提供）")
	}

	nameservers := make([]string, 0, len(data.Nameservers))
	for _, item := range data.Nameservers {
		if item.LDHName != "" {
			nameservers = append(nameservers, strings.ToLower(item.LDHName))
		}
	}
	info.Set("名称服务器", orDefault(strings.Join(nameservers, ", "), "（未提供）"))

	for _, event := range data.Events {
		switch event.EventAction {
		case "registration":
			info.Set("注册时间", event.EventDate)
		case "expiration":
			info.Set("到期时间", event.EventDate)
			info.Set("剩余天数", remainingDaysText(event.EventDate))
		case "last changed", "last update of RDAP database":
			info.Set("最后更新", event.EventDate)
		}
	}
	if data.Handle != "" {
		info.Set("注册局句柄", data.Handle)
	}
	if id := rdapRegistrarIANA(data); id != "" {
		info.Set("注册商 IANA ID", id)
	}
	info.Set("数据来源", "RDAP（rdap.org 重定向至注册局）")

	events := make([]map[string]any, 0, len(data.Events))
	for _, event := range data.Events {
		events = append(events, map[string]any{"action": event.EventAction, "date": event.EventDate})
	}
	if len(events) == 0 {
		events = append(events, map[string]any{"action": "（RDAP 未返回时间线）", "date": "-"})
	}

	raw := ""
	if wantRaw && len(data.raw) > 0 {
		var pretty bytes.Buffer
		if err := json.Indent(&pretty, data.raw, "", "  "); err == nil {
			raw = pretty.String()
		} else {
			raw = string(data.raw)
		}
	}

	return map[string]any{"info": info, "events": events, "rawJson": raw}
}

// rdapRegistrar 从实体列表中找出角色为 registrar 的实体并返回其名称。
func rdapRegistrar(data *rdapResponse) string {
	for _, entity := range data.Entities {
		if !hasRole(entity.Roles, "registrar") {
			continue
		}
		if name := vcardFullName(entity.VcardArray); name != "" {
			return name
		}
	}
	return ""
}

// rdapRegistrarIANA 提取注册商实体的 IANA Registrar ID。
func rdapRegistrarIANA(data *rdapResponse) string {
	for _, entity := range data.Entities {
		if !hasRole(entity.Roles, "registrar") {
			continue
		}
		for _, publicID := range entity.PublicIDs {
			if strings.EqualFold(publicID.Type, "IANA Registrar ID") {
				return publicID.Identifier
			}
		}
	}
	return ""
}

// hasRole 忽略大小写判断角色列表是否包含指定角色。
func hasRole(roles []string, want string) bool {
	for _, role := range roles {
		if strings.EqualFold(role, want) {
			return true
		}
	}
	return false
}

// vcardFullName 从 RDAP 的 jCard 结构中取出 fn 字段，结构为 ["vcard", [["version",{},...],["fn",{},"text","名称"]]]。
func vcardFullName(array []any) string {
	if len(array) < 2 {
		return ""
	}
	entries, ok := array[1].([]any)
	if !ok {
		return ""
	}
	for _, entry := range entries {
		fields, ok := entry.([]any)
		if !ok || len(fields) < 4 {
			continue
		}
		if key, _ := fields[0].(string); strings.EqualFold(key, "fn") {
			if value, ok := fields[3].(string); ok {
				return value
			}
		}
	}
	return ""
}

// remainingDaysText 计算距到期时间的剩余天数，负值表示已过期。
func remainingDaysText(dateText string) string {
	parsed, err := parseFlexibleTime(dateText)
	if err != nil {
		return "-"
	}
	days := int(time.Until(parsed).Hours() / 24)
	if days < 0 {
		return fmt.Sprintf("已过期 %d 天", -days)
	}
	return fmt.Sprintf("%d 天", days)
}

// parseFlexibleTime 逐一尝试常见时间布局，兼容各注册局不一致的时间格式。
func parseFlexibleTime(text string) (time.Time, error) {
	text = strings.TrimSpace(text)
	for _, layout := range []string{time.RFC3339, "2006-01-02T15:04:05Z", "2006-01-02 15:04:05", "2006-01-02"} {
		if parsed, err := time.Parse(layout, text); err == nil {
			return parsed, nil
		}
	}
	return time.Time{}, fmt.Errorf("无法解析时间：%s", text)
}

// queryWhois43 直连 43 端口 whois：先查注册局服务器，再跟随 referral 到权威服务器。
func (s *Services) queryWhois43(ctx context.Context, domain string) (string, string, error) {
	server := pickWhoisServer(domain)
	if server == "" {
		// 本地表未收录该后缀时，先向 IANA 查询该 TLD 的权威 whois 服务器
		tld := domain[strings.LastIndex(domain, ".")+1:]
		ianaText, err := whoisDial(ctx, ianaWhoisServer, tld)
		if err != nil {
			return "", "", fmt.Errorf("IANA whois 查询失败：%w", err)
		}
		server = findField(ianaText, "whois")
		if server == "" {
			return ianaText, ianaWhoisServer, nil
		}
	}

	text, err := whoisDial(ctx, server, domain)
	if err != nil {
		return "", server, err
	}
	// Verisign 等注册局只返回摘要，referral 服务器才有完整注册信息
	if referral := findField(text, "Registrar WHOIS Server", "ReferralServer"); referral != "" {
		referral = strings.TrimPrefix(referral, "whois://")
		if !strings.EqualFold(referral, server) && net.ParseIP(referral) == nil {
			if detailed, detailErr := whoisDial(ctx, referral, domain); detailErr == nil && len(detailed) > len(text) {
				return detailed, referral, nil
			}
		}
	}
	return text, server, nil
}

// pickWhoisServer 从完整后缀往短后缀逐级匹配，例如 a.b.example.com.cn 先试 com.cn 再试 cn。
func pickWhoisServer(domain string) string {
	labels := strings.Split(strings.ToLower(strings.TrimSuffix(domain, ".")), ".")
	for start := 1; start < len(labels); start++ {
		if server, ok := whoisServers[strings.Join(labels[start:], ".")]; ok {
			return server
		}
	}
	return ""
}

// whoisDial 按 whois 协议直连服务器 43 端口：写入 "查询词\r\n"，读取到连接关闭为止。
func whoisDial(ctx context.Context, server, query string) (string, error) {
	dialCtx, cancel := context.WithTimeout(ctx, whoisTimeout)
	defer cancel()

	dialer := &net.Dialer{Timeout: whoisTimeout}
	conn, err := dialer.DialContext(dialCtx, "tcp", net.JoinHostPort(server, whoisPort))
	if err != nil {
		return "", err
	}
	defer conn.Close()
	if err = conn.SetDeadline(time.Now().Add(whoisTimeout)); err != nil {
		return "", err
	}
	if _, err = io.WriteString(conn, query+"\r\n"); err != nil {
		return "", err
	}
	// 限制读取上限，防止异常服务器灌入超大响应
	payload, err := io.ReadAll(io.LimitReader(conn, whoisMaxBytes))
	if err != nil {
		return "", err
	}
	text := string(payload)
	if strings.TrimSpace(text) == "" {
		return "", fmt.Errorf("%s 返回空响应", server)
	}
	return text, nil
}

// findField 在 whois 文本中按 "键: 值" 逐行查找首个匹配 key 的非空值。
func findField(text string, keys ...string) string {
	scanner := bufio.NewScanner(strings.NewReader(text))
	scanner.Buffer(make([]byte, 0, 64<<10), 1<<20)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		// 跳过注释行（各注册局分别以 # 或 % 开头）
		if strings.HasPrefix(line, "#") || strings.HasPrefix(line, "%") {
			continue
		}
		name, value, found := strings.Cut(line, ":")
		if !found {
			continue
		}
		name = strings.ToLower(strings.TrimSpace(name))
		for _, key := range keys {
			if name == strings.ToLower(key) {
				if trimmed := strings.TrimSpace(value); trimmed != "" {
					return trimmed
				}
			}
		}
	}
	return ""
}

// whoisFieldMap 把各家注册局差异较大的字段名归一到统一的中文键。
var whoisFieldMap = []struct {
	label string
	keys  []string
}{
	{"域名", []string{"domain name", "domain"}},
	{"注册商", []string{"registrar", "registrar name", "sponsoring registrar"}},
	{"注册商 IANA ID", []string{"registrar iana id"}},
	{"注册商 URL", []string{"registrar url"}},
	{"注册商 whois 服务器", []string{"registrar whois server"}},
	{"注册时间", []string{"creation date", "created", "registration time", "created date", "registered on"}},
	{"到期时间", []string{"registry expiry date", "expiration date", "registrar registration expiration date", "expiration time", "expiry date", "paid-till"}},
	{"最后更新", []string{"updated date", "last updated", "last update", "modification date", "changed"}},
	{"状态", []string{"domain status", "status", "epp status"}},
	{"注册人", []string{"registrant", "registrant organization", "registrant org", "registrant name"}},
	{"注册人邮箱", []string{"registrant email", "registrar abuse contact email"}},
	{"名称服务器", []string{"name server", "nserver", "nameservers", "dns"}},
	{"DNSSEC", []string{"dnssec"}},
}

// buildWhoisTextResult 解析 43 端口 whois 的自由文本，归一成与 RDAP 相同的 info / events / rawJson 结构。
func buildWhoisTextResult(domain, server, text string, wantRaw bool) map[string]any {
	values := map[string][]string{}
	statuses := make([]string, 0, 4)
	nameservers := make([]string, 0, 4)

	scanner := bufio.NewScanner(strings.NewReader(text))
	scanner.Buffer(make([]byte, 0, 64<<10), 1<<20)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "%") || strings.HasPrefix(line, ";") {
			continue
		}
		// ">>>" 包裹的是注册局自动生成的提示文案，不是字段数据
		if strings.Contains(line, ">>>") {
			continue
		}
		name, value, found := strings.Cut(line, ":")
		if !found {
			continue
		}
		key := strings.ToLower(strings.TrimSpace(name))
		trimmed := strings.TrimSpace(value)
		if trimmed == "" {
			continue
		}
		values[key] = append(values[key], trimmed)
	}

	info := resp.NewKV()
	info.Set("域名", strings.ToUpper(domain))
	for _, field := range whoisFieldMap {
		for _, key := range field.keys {
			if entries, ok := values[key]; ok && len(entries) > 0 {
				if field.label == "域名" {
					continue
				}
				switch field.label {
				case "状态":
					statuses = append(statuses, entries...)
				case "名称服务器":
					nameservers = append(nameservers, entries...)
				default:
					info.Set(field.label, strings.Join(entries, ", "))
				}
				break
			}
		}
	}
	if len(statuses) > 0 {
		info.Set("状态", strings.Join(dedupe(statuses), ", "))
	}
	if len(nameservers) > 0 {
		info.Set("名称服务器", strings.Join(dedupe(nameservers), ", "))
	}
	if expiry := info.Get("到期时间"); expiry != "" {
		info.Set("剩余天数", remainingDaysText(expiry))
	}
	info.Set("数据来源", fmt.Sprintf("43 端口 whois（%s）", server))

	events := make([]map[string]any, 0, 3)
	for _, pair := range []struct{ action, key string }{
		{"registration", "注册时间"},
		{"expiration", "到期时间"},
		{"last changed", "最后更新"},
	} {
		if value := info.Get(pair.key); value != "" {
			events = append(events, map[string]any{"action": pair.action, "date": value})
		}
	}
	if len(events) == 0 {
		events = append(events, map[string]any{"action": "（whois 文本中未识别到时间字段）", "date": "-"})
	}

	raw := ""
	if wantRaw {
		raw = text
	}
	return map[string]any{"info": info, "events": events, "rawJson": raw}
}

// whoisIP 查询 IP 归属：先问 ARIN，再跟随其返回的 ReferralServer 到对应 RIR。
func (s *Services) whoisIP(ctx context.Context, ip string, wantRaw bool) (map[string]any, error) {
	text, server, err := s.queryIPWhois(ctx, ip)
	if err != nil {
		return nil, resp.Upstream("IP whois 查询失败：%v", err)
	}

	info := resp.NewKV()
	info.Set("IP", ip)
	for _, field := range []struct{ label, key string }{
		{"网络名称", "netname"},
		{"组织名称", "orgname"},
		{"组织", "org-name"},
		{"国家/地区", "country"},
		{"地址", "address"},
		{"网段", "inetnum"},
		{"CIDR", "cidr"},
		{"网络类型", "nettype"},
		{"注册机构", "org"},
		{"注册时间", "created"},
		{"最后更新", "last-modified"},
		{"联系人", "admin-c"},
		{"备注", "descr"},
	} {
		if value := findField(text, field.key); value != "" {
			info.Set(field.label, value)
		}
	}
	info.Set("数据来源", fmt.Sprintf("43 端口 whois（%s）", server))

	events := []map[string]any{}
	if created := findField(text, "created"); created != "" {
		events = append(events, map[string]any{"action": "registration", "date": created})
	}
	if changed := findField(text, "last-modified"); changed != "" {
		events = append(events, map[string]any{"action": "last changed", "date": changed})
	}
	if len(events) == 0 {
		events = append(events, map[string]any{"action": "（whois 文本中未识别到时间字段）", "date": "-"})
	}

	raw := ""
	if wantRaw {
		raw = text
	}
	return map[string]any{"info": info, "events": events, "rawJson": raw}, nil
}

// queryIPWhois 按 IP 所属号段选择 RIR 服务器（默认 ARIN），并跟随 ReferralServer 到实际管理机构。
func (s *Services) queryIPWhois(ctx context.Context, ip string) (string, string, error) {
	parsed := net.ParseIP(ip)
	server := "whois.arin.net"
	// ARIN 的查询前缀：n 返回简要记录，IPv6 改用 z 取完整记录
	query := "n " + ip
	if parsed != nil && parsed.To4() == nil {
		query = "z " + ip
	}
	if isEuropeanIP(parsed) {
		server, query = "whois.ripe.net", "-B "+ip
	} else if isAPNICRange(parsed) {
		server, query = "whois.apnic.net", ip
	}

	text, err := whoisDial(ctx, server, query)
	if err != nil {
		return "", server, err
	}
	if referral := findField(text, "ReferralServer"); referral != "" {
		referral = strings.TrimPrefix(strings.TrimPrefix(referral, "whois://"), "rwhois://")
		if host, _, splitErr := net.SplitHostPort(referral); splitErr == nil {
			if detailed, detailErr := whoisDial(ctx, host, ip); detailErr == nil {
				return detailed, host, nil
			}
		}
	}
	return text, server, nil
}

// isEuropeanIP 粗判 IP 是否落在 RIPE NCC（欧洲）管理的号段，命中则直接查 RIPE。
func isEuropeanIP(ip net.IP) bool {
	if ip == nil {
		return false
	}
	for _, cidr := range []string{"62.0.0.0/8", "77.0.0.0/8", "78.0.0.0/8", "79.0.0.0/8", "80.0.0.0/8", "81.0.0.0/8", "82.0.0.0/8", "83.0.0.0/8", "84.0.0.0/8", "85.0.0.0/8", "86.0.0.0/8", "87.0.0.0/8", "88.0.0.0/8", "89.0.0.0/8", "90.0.0.0/8", "91.0.0.0/8", "92.0.0.0/8", "93.0.0.0/8", "94.0.0.0/8", "95.0.0.0/8", "212.0.0.0/8", "213.0.0.0/8", "217.0.0.0/8"} {
		if _, network, err := net.ParseCIDR(cidr); err == nil && network.Contains(ip) {
			return true
		}
	}
	return false
}

// isAPNICRange 粗判 IP 是否落在 APNIC（亚太）管理的号段，命中则直接查 APNIC。
func isAPNICRange(ip net.IP) bool {
	if ip == nil {
		return false
	}
	for _, cidr := range []string{"1.0.0.0/8", "14.0.0.0/8", "27.0.0.0/8", "36.0.0.0/8", "39.0.0.0/8", "42.0.0.0/8", "49.0.0.0/8", "58.0.0.0/7", "60.0.0.0/8", "61.0.0.0/8", "101.0.0.0/8", "103.0.0.0/8", "106.0.0.0/8", "110.0.0.0/7", "112.0.0.0/7", "114.0.0.0/8", "115.0.0.0/8", "116.0.0.0/8", "117.0.0.0/8", "118.0.0.0/8", "119.0.0.0/8", "120.0.0.0/8", "121.0.0.0/8", "122.0.0.0/8", "123.0.0.0/8", "124.0.0.0/8", "125.0.0.0/8", "126.0.0.0/8", "133.0.0.0/8", "150.0.0.0/8", "153.0.0.0/8", "163.0.0.0/8", "171.0.0.0/8", "175.0.0.0/8", "180.0.0.0/8", "182.0.0.0/8", "183.0.0.0/8", "202.0.0.0/8", "203.0.0.0/8", "210.0.0.0/8", "211.0.0.0/8", "218.0.0.0/8", "219.0.0.0/8", "220.0.0.0/8", "221.0.0.0/8", "222.0.0.0/8", "223.0.0.0/8"} {
		if _, network, err := net.ParseCIDR(cidr); err == nil && network.Contains(ip) {
			return true
		}
	}
	return false
}

// dedupe 忽略大小写与首尾空白去重，保留首次出现顺序。
func dedupe(items []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(items))
	for _, item := range items {
		normalized := strings.ToLower(strings.TrimSpace(item))
		if normalized == "" || seen[normalized] {
			continue
		}
		seen[normalized] = true
		out = append(out, strings.TrimSpace(item))
	}
	return out
}

// orDefault 在值为空白时返回兜底文案。
func orDefault(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}
