package service

import (
	"context"
	"fmt"
	"math/rand/v2"
	"net"
	"strings"
	"time"

	"golang.org/x/net/dns/dnsmessage"
	"mycloud-tools-admin/internal/netx"
	"mycloud-tools-admin/internal/resp"
)

// dnsServers 映射前端 provider 选项到具体的 UDP 53 服务端。
var dnsServers = map[string]string{
	"google":     "8.8.8.8:53",
	"cloudflare": "1.1.1.1:53",
	"aliyun":     "223.5.5.5:53",
	"dnspod":     "119.29.29.29:53",
	"opendns":    "208.67.222.222:53",
}

// dnsStatusText 把 DNS 响应头中的 RCODE 映射为中文说明，供前端状态栏展示。
var dnsStatusText = map[int]string{
	0: "NOERROR 查询成功",
	1: "FORMERR 请求格式错误",
	2: "SERVFAIL 服务器失败",
	3: "NXDOMAIN 域名不存在",
	4: "NOTIMP 未实现",
	5: "REFUSED 拒绝查询",
}

// dnsRecordTypes 与前端 DNS_RECORD_TYPES 保持一致。
var dnsRecordTypes = []string{"A", "AAAA", "CNAME", "MX", "TXT", "NS", "SOA", "PTR", "CAA", "SRV"}

// dnsTimeout 是单次 DNS 查询的总超时，UDP 收发与 TCP 回退共用。
const dnsTimeout = 5 * time.Second

// dnsStatusName 将 RCODE 转成带中文说明的状态文本，未知码原样输出数值。
func dnsStatusName(code int) string {
	if text, ok := dnsStatusText[code]; ok {
		return text
	}
	return fmt.Sprintf("未知状态码 %d", code)
}

// ResolveDNS 按记录类型逐项查询，返回与前端本地模式同构的 table + status。
func (s *Services) ResolveDNS(ctx context.Context, domain string, types []string, provider string) (map[string]any, error) {
	parsedDomain, err := netx.ParseDomain(domain)
	if err != nil {
		return nil, err
	}
	name := parsedDomain.Domain
	if name == "" {
		return nil, resp.MissingParam("域名")
	}
	if len(types) == 0 {
		types = []string{"A"}
	}

	server, useSystem, err := dnsTarget(provider)
	if err != nil {
		return nil, err
	}

	rows := make([]map[string]any, 0, len(types)*2)
	status := resp.NewKV()

	for _, rawType := range types {
		recordType := strings.ToUpper(strings.TrimSpace(rawType))
		if recordType == "" {
			continue
		}
		code, answers := s.queryOne(ctx, name, recordType, server, useSystem)
		status.Set(recordType, dnsStatusName(code))
		if len(answers) == 0 {
			rows = append(rows, map[string]any{"type": recordType, "name": name, "ttl": "-", "data": "（无记录）"})
			continue
		}
		for _, answer := range answers {
			rows = append(rows, map[string]any{
				"type": answer.recordType,
				"name": strings.TrimSuffix(answer.name, "."),
				"ttl":  answer.ttl,
				"data": answer.data,
			})
		}
	}

	status.Set("域名", name)
	status.Set("解析服务", providerLabel(provider, server, useSystem))
	status.Set("记录数", fmt.Sprint(len(rows)))

	return map[string]any{"table": rows, "status": status}, nil
}

// dnsAnswer 是统一后的单条解析结果，屏蔽原始报文查询与系统解析器的输出差异。
type dnsAnswer struct {
	recordType string
	name       string
	ttl        string
	data       string
}

// dnsTarget 解析 provider 参数：内置服务商映射、system 走操作系统解析器，
// 也接受直接填写的 DNS 服务器 IP（可带端口）。
func dnsTarget(provider string) (server string, useSystem bool, err error) {
	provider = strings.TrimSpace(strings.ToLower(provider))
	if provider == "" || provider == "system" || provider == "os" {
		return "", true, nil
	}
	if mapped, ok := dnsServers[provider]; ok {
		return mapped, false, nil
	}
	// 允许直接填写内网 DNS 服务器地址，例如 192.168.1.1 或 10.0.0.53:5353
	host, port, splitErr := net.SplitHostPort(provider)
	if splitErr != nil {
		host, port = provider, "53"
	}
	if net.ParseIP(host) == nil {
		return "", false, resp.BadParam("未知的解析服务：%s（可选 google / cloudflare / aliyun / system，或直接填写 DNS 服务器 IP）", provider)
	}
	if value := atoiDefault(port, 53); value < 1 || value > 65535 {
		return "", false, resp.OutOfRange("DNS 端口超出 1-65535：%s", port)
	}
	return net.JoinHostPort(host, port), false, nil
}

// providerLabel 生成状态栏里展示用的解析服务名称。
func providerLabel(provider, server string, useSystem bool) string {
	if useSystem {
		return "system（操作系统解析器，可解析内网域名）"
	}
	if server == "" {
		return provider
	}
	return fmt.Sprintf("%s（%s）", provider, server)
}

// queryOne 按 useSystem 分发：系统解析器或直连指定服务器的原始报文查询。
func (s *Services) queryOne(ctx context.Context, name, recordType, server string, useSystem bool) (int, []dnsAnswer) {
	if useSystem {
		answers, err := s.queryBySystemResolver(ctx, name, recordType)
		if err != nil {
			return 2, nil
		}
		return 0, answers
	}
	return s.queryByRawDNS(ctx, name, recordType, server)
}

// queryByRawDNS 自行构造 DNS 报文直连指定服务器，因此能拿到 TTL，并支持 SOA/CAA/SRV 等类型。
func (s *Services) queryByRawDNS(ctx context.Context, name, recordType, server string) (int, []dnsAnswer) {
	messageType, ok := dnsMessageType(recordType)
	if !ok {
		return 4, nil
	}
	queryCtx, cancel := context.WithTimeout(ctx, dnsTimeout)
	defer cancel()

	query, err := buildDNSQuery(name, messageType)
	if err != nil {
		return 2, nil
	}

	dialer := &net.Dialer{Timeout: dnsTimeout}
	conn, err := dialer.DialContext(queryCtx, "udp", server)
	if err != nil {
		return 2, nil
	}
	defer conn.Close()

	if err = conn.SetDeadline(time.Now().Add(dnsTimeout)); err != nil {
		return 2, nil
	}
	if _, err = conn.Write(query); err != nil {
		return 2, nil
	}
	// UDP 数据报最大 64KB，准备满长度缓冲区一次读入应答
	buffer := make([]byte, 65535)
	length, err := conn.Read(buffer)
	if err != nil {
		return 2, nil
	}

	payload, header, parseErr := parseDNSMessage(buffer[:length])
	if parseErr != nil {
		return 2, nil
	}
	if header.Truncated {
		tcpPayload, tcpHeader, tcpErr := queryOverTCP(queryCtx, server, query)
		if tcpErr == nil {
			payload, header = tcpPayload, tcpHeader
		}
	}

	answers := make([]dnsAnswer, 0, len(payload))
	for _, resource := range payload {
		// 一次查询的应答里可能混有 CNAME、A、AAAA 等多种记录，
		// 类型必须取记录自身的 Type，不能沿用查询时指定的类型。
		actualType := dnsTypeName(resource.header.Type)
		if actualType == "OPT" {
			continue
		}
		answers = append(answers, dnsAnswer{
			recordType: actualType,
			name:       strings.TrimSuffix(resource.header.Name.String(), "."),
			ttl:        fmt.Sprint(resource.header.TTL),
			data:       formatResource(resource.header.Type, resource.body),
		})
	}
	return int(header.RCode), answers
}

// dnsTypeName 把 dnsmessage.Type 转成前端展示用的记录类型名。
func dnsTypeName(kind dnsmessage.Type) string {
	switch kind {
	case dnsmessage.TypeA:
		return "A"
	case dnsmessage.TypeNS:
		return "NS"
	case dnsmessage.TypeCNAME:
		return "CNAME"
	case dnsmessage.TypeSOA:
		return "SOA"
	case dnsmessage.TypePTR:
		return "PTR"
	case dnsmessage.TypeMX:
		return "MX"
	case dnsmessage.TypeTXT:
		return "TXT"
	case dnsmessage.TypeAAAA:
		return "AAAA"
	case dnsmessage.TypeSRV:
		return "SRV"
	case dnsmessage.TypeOPT:
		return "OPT"
	}
	if uint16(kind) == 257 {
		return "CAA"
	}
	return kind.String()
}

// dnsResource 成对保存资源记录的头部与正文，供后续按类型格式化。
type dnsResource struct {
	header dnsmessage.ResourceHeader
	body   dnsmessage.ResourceBody
}

// buildDNSQuery 构造一条标准的 DNS 查询报文（头部 + 单个 Question）。
func buildDNSQuery(name string, messageType dnsmessage.Type) ([]byte, error) {
	// DNS 报文中的域名必须以根标签 "." 结尾，否则会被服务器当作相对名处理
	fqdn := strings.TrimSuffix(name, ".") + "."
	parsedName, err := dnsmessage.NewName(fqdn)
	if err != nil {
		return nil, err
	}
	// 头部：随机事务 ID 用于把应答与本次查询匹配并降低缓存投毒风险；
	// RD 置位，请求服务器做递归查询而不是只返回指引
	builder := dnsmessage.NewBuilder(make([]byte, 0, 512), dnsmessage.Header{
		ID:               uint16(rand.IntN(1 << 16)),
		RecursionDesired: true,
	})
	if err = builder.StartQuestions(); err != nil {
		return nil, err
	}
	if err = builder.Question(dnsmessage.Question{
		Name:  parsedName,
		Type:  messageType,
		Class: dnsmessage.ClassINET,
	}); err != nil {
		return nil, err
	}
	return builder.Finish()
}

// parseDNSMessage 解析完整 DNS 应答报文，返回 Answer 段的资源记录（无应答时退回 Authority 段）。
func parseDNSMessage(payload []byte) ([]dnsResource, dnsmessage.Header, error) {
	var parser dnsmessage.Parser
	header, err := parser.Start(payload)
	if err != nil {
		return nil, header, err
	}
	// dnsmessage.Parser 必须按 Question → Answer → Authority → Additional 的顺序消费各段，
	// 跳过中间段会导致后续解析失败，因此即使不关心 Question 也要先读完
	if _, err = parser.AllQuestions(); err != nil {
		return nil, header, err
	}
	resources, err := parser.AllAnswers()
	if err != nil {
		return nil, header, err
	}
	authorities, _ := parser.AllAuthorities()
	out := make([]dnsResource, 0, len(resources)+len(authorities))
	for _, resource := range resources {
		out = append(out, dnsResource{header: resource.Header, body: resource.Body})
	}
	// SOA 常出现在 Authority 段（NXDOMAIN 时），一并返回便于排查
	if len(resources) == 0 {
		for _, resource := range authorities {
			out = append(out, dnsResource{header: resource.Header, body: resource.Body})
		}
	}
	return out, header, nil
}

// queryOverTCP 在 UDP 应答被截断（TC 位）时按 RFC 1035 改用 TCP 重查；
// TCP 上的 DNS 报文需要 2 字节大端长度前缀成帧。
func queryOverTCP(ctx context.Context, server string, query []byte) ([]dnsResource, dnsmessage.Header, error) {
	dialer := &net.Dialer{Timeout: dnsTimeout}
	conn, err := dialer.DialContext(ctx, "tcp", server)
	if err != nil {
		return nil, dnsmessage.Header{}, err
	}
	defer conn.Close()
	if err = conn.SetDeadline(time.Now().Add(dnsTimeout)); err != nil {
		return nil, dnsmessage.Header{}, err
	}
	// 2 字节大端长度前缀，是 TCP DNS 的成帧方式
	prefix := []byte{byte(len(query) >> 8), byte(len(query))}
	if _, err = conn.Write(append(prefix, query...)); err != nil {
		return nil, dnsmessage.Header{}, err
	}
	lengthBuffer := make([]byte, 2)
	if _, err = readFull(conn, lengthBuffer); err != nil {
		return nil, dnsmessage.Header{}, err
	}
	length := int(lengthBuffer[0])<<8 | int(lengthBuffer[1])
	if length <= 0 || length > 65535 {
		return nil, dnsmessage.Header{}, fmt.Errorf("DNS over TCP 长度非法：%d", length)
	}
	payload := make([]byte, length)
	if _, err = readFull(conn, payload); err != nil {
		return nil, dnsmessage.Header{}, err
	}
	return parseDNSMessage(payload)
}

// readFull 循环读取直到填满缓冲区，TCP 流式返回可能分多次到达。
func readFull(conn net.Conn, buffer []byte) (int, error) {
	total := 0
	for total < len(buffer) {
		read, err := conn.Read(buffer[total:])
		if err != nil {
			return total + read, err
		}
		total += read
	}
	return total, nil
}

// dnsMessageType 把记录类型字符串映射为 dnsmessage.Type；
// CAA（类型号 257）在 dnsmessage 中没有现成常量，直接用数值。
func dnsMessageType(recordType string) (dnsmessage.Type, bool) {
	switch recordType {
	case "A":
		return dnsmessage.TypeA, true
	case "AAAA":
		return dnsmessage.TypeAAAA, true
	case "CNAME":
		return dnsmessage.TypeCNAME, true
	case "MX":
		return dnsmessage.TypeMX, true
	case "TXT":
		return dnsmessage.TypeTXT, true
	case "NS":
		return dnsmessage.TypeNS, true
	case "SOA":
		return dnsmessage.TypeSOA, true
	case "PTR":
		return dnsmessage.TypePTR, true
	case "SRV":
		return dnsmessage.TypeSRV, true
	case "CAA":
		return dnsmessage.Type(257), true
	default:
		return 0, false
	}
}

// formatResource 按记录类型把报文正文格式化成展示文本。
func formatResource(kind dnsmessage.Type, body dnsmessage.ResourceBody) string {
	switch resource := body.(type) {
	case *dnsmessage.AResource:
		// A 记录正文是 [4]byte 定长数组，需转切片后才能交给 net.IP
		return net.IP(resource.A[:]).String()
	case *dnsmessage.AAAAResource:
		// 同理，AAAA 记录正文是 [16]byte
		return net.IP(resource.AAAA[:]).String()
	case *dnsmessage.CNAMEResource:
		return strings.TrimSuffix(resource.CNAME.String(), ".")
	case *dnsmessage.PTRResource:
		return strings.TrimSuffix(resource.PTR.String(), ".")
	case *dnsmessage.NSResource:
		return strings.TrimSuffix(resource.NS.String(), ".")
	case *dnsmessage.MXResource:
		target := strings.TrimSuffix(resource.MX.String(), ".")
		if target == "" {
			// RFC 7505 的「空 MX」用根域名 . 表示该域不接收邮件
			target = "."
		}
		return fmt.Sprintf("%d %s", resource.Pref, target)
	case *dnsmessage.TXTResource:
		return strings.Join(resource.TXT, "")
	case *dnsmessage.SRVResource:
		return fmt.Sprintf("%d %d %d %s", resource.Priority, resource.Weight, resource.Port, strings.TrimSuffix(resource.Target.String(), "."))
	case *dnsmessage.SOAResource:
		// 注意 SOA 的字段命名：主权威服务器叫 NS、管理员邮箱叫 MBox，与 NS 记录无关，容易踩坑
		return fmt.Sprintf("mname=%s rname=%s serial=%d refresh=%d retry=%d expire=%d minTTL=%d",
			strings.TrimSuffix(resource.NS.String(), "."),
			strings.TrimSuffix(resource.MBox.String(), "."),
			resource.Serial, resource.Refresh, resource.Retry, resource.Expire, resource.MinTTL)
	case *dnsmessage.OPTResource:
		return fmt.Sprintf("（OPT %d 字节）", len(resource.Options))
	case *dnsmessage.UnknownResource:
		if kind == 257 {
			return formatCAA(resource.Data)
		}
		if len(resource.Data) == 0 {
			return fmt.Sprintf("（%s 类型无数据）", kind.String())
		}
		return fmt.Sprintf("（%s 类型暂不支持文本化，%d 字节原始数据）", kind.String(), len(resource.Data))
	default:
		return fmt.Sprintf("（%s 类型暂不支持文本化）", kind.String())
	}
}

// formatCAA 手工解码 CAA 记录：1 字节 flag + 1 字节 tag 长度 + tag + value。
func formatCAA(data []byte) string {
	if len(data) < 2 {
		return "（CAA 数据不完整）"
	}
	flag := data[0]
	tagLength := int(data[1])
	if 2+tagLength > len(data) {
		return "（CAA 数据不完整）"
	}
	tag := string(data[2 : 2+tagLength])
	value := strings.Trim(string(data[2+tagLength:]), `"`)
	critical := ""
	if flag&0x80 != 0 {
		critical = " [critical]"
	}
	return fmt.Sprintf("%s \"%s\"%s", tag, value, critical)
}

// queryBySystemResolver 走操作系统解析器，能解析内网域名与 hosts 文件，但拿不到 TTL。
func (s *Services) queryBySystemResolver(ctx context.Context, name, recordType string) ([]dnsAnswer, error) {
	resolver := net.DefaultResolver
	queryCtx, cancel := context.WithTimeout(ctx, dnsTimeout)
	defer cancel()

	row := func(data string) dnsAnswer {
		return dnsAnswer{recordType: recordType, name: name, ttl: "-", data: data}
	}

	switch recordType {
	case "A", "AAAA":
		// LookupIPAddr 会同时返回 IPv4 与 IPv6 结果，需要按记录类型过滤
		ips, err := resolver.LookupIPAddr(queryCtx, name)
		if err != nil {
			return nil, err
		}
		out := make([]dnsAnswer, 0, len(ips))
		for _, entry := range ips {
			isV4 := entry.IP.To4() != nil
			if recordType == "A" && !isV4 {
				continue
			}
			if recordType == "AAAA" && isV4 {
				continue
			}
			out = append(out, row(entry.IP.String()))
		}
		return out, nil
	case "CNAME":
		canonical, err := resolver.LookupCNAME(queryCtx, name)
		if err != nil {
			return nil, err
		}
		canonical = strings.TrimSuffix(canonical, ".")
		if canonical == "" || canonical == name {
			return nil, nil
		}
		return []dnsAnswer{row(canonical)}, nil
	case "MX":
		records, err := resolver.LookupMX(queryCtx, name)
		if err != nil {
			return nil, err
		}
		out := make([]dnsAnswer, 0, len(records))
		for _, record := range records {
			out = append(out, row(fmt.Sprintf("%d %s", record.Pref, strings.TrimSuffix(record.Host, "."))))
		}
		return out, nil
	case "TXT":
		records, err := resolver.LookupTXT(queryCtx, name)
		if err != nil {
			return nil, err
		}
		out := make([]dnsAnswer, 0, len(records))
		for _, record := range records {
			out = append(out, row(record))
		}
		return out, nil
	case "NS":
		records, err := resolver.LookupNS(queryCtx, name)
		if err != nil {
			return nil, err
		}
		out := make([]dnsAnswer, 0, len(records))
		for _, record := range records {
			out = append(out, row(strings.TrimSuffix(record.Host, ".")))
		}
		return out, nil
	case "PTR":
		records, err := resolver.LookupAddr(queryCtx, name)
		if err != nil {
			return nil, err
		}
		out := make([]dnsAnswer, 0, len(records))
		for _, record := range records {
			out = append(out, row(strings.TrimSuffix(record, ".")))
		}
		return out, nil
	case "SRV":
		_, records, err := resolver.LookupSRV(queryCtx, "", "", name)
		if err != nil {
			return nil, err
		}
		out := make([]dnsAnswer, 0, len(records))
		for _, record := range records {
			out = append(out, row(fmt.Sprintf("%d %d %d %s", record.Priority, record.Weight, record.Port, strings.TrimSuffix(record.Target, "."))))
		}
		return out, nil
	default:
		return nil, fmt.Errorf("操作系统解析器不支持 %s 记录，请指定 DNS 服务器地址", recordType)
	}
}

// ResolveDomain 输出域名最终解析到的 IP 与 CNAME 链。
func (s *Services) ResolveDomain(ctx context.Context, domain, provider string, wantIPv6 bool) (map[string]any, error) {
	parsedDomain, err := netx.ParseDomain(domain)
	if err != nil {
		return nil, err
	}
	name := parsedDomain.Domain
	if name == "" {
		return nil, resp.MissingParam("域名")
	}
	server, useSystem, err := dnsTarget(provider)
	if err != nil {
		return nil, err
	}

	aStatus, aAnswers := s.queryOne(ctx, name, "A", server, useSystem)
	cnameStatus, cnameAnswers := s.queryOne(ctx, name, "CNAME", server, useSystem)

	// 一次 A 查询的应答里常混有 CNAME，CNAME 查询的应答里也会带 A，
	// 因此按记录自身类型挑选，避免把 CNAME 目标当成 IP。
	ips := make([]string, 0, len(aAnswers))
	ttl := ""
	for _, answer := range aAnswers {
		if answer.recordType != "A" {
			continue
		}
		if answer.data != "" && answer.data != "（无记录）" {
			ips = append(ips, answer.data)
			if ttl == "" && answer.ttl != "-" {
				ttl = answer.ttl
			}
		}
	}
	v4Count := len(ips)

	chain := make([]string, 0, len(cnameAnswers))
	for _, answer := range cnameAnswers {
		if answer.recordType != "CNAME" {
			continue
		}
		if answer.data != "" && answer.data != "（无记录）" {
			chain = append(chain, fmt.Sprintf("%s → %s", strings.TrimSuffix(answer.name, "."), answer.data))
		}
	}
	v6Count := 0
	if wantIPv6 {
		_, v6Answers := s.queryOne(ctx, name, "AAAA", server, useSystem)
		for _, answer := range v6Answers {
			if answer.recordType != "AAAA" {
				continue
			}
			if answer.data != "" && answer.data != "（无记录）" {
				ips = append(ips, answer.data)
				v6Count++
			}
		}
	}

	detail := resp.NewKV()
	detail.Set("域名", name)
	detail.Set("查询状态", dnsStatusName(aStatus))
	detail.Set("IPv4数量", fmt.Sprint(v4Count))
	detail.Set("IPv6数量", fmt.Sprint(v6Count))
	detail.Set("解析服务", providerLabel(provider, server, useSystem))
	if cnameStatus != 0 {
		detail.Set("CNAME 查询状态", dnsStatusName(cnameStatus))
	}
	if len(ips) > 0 {
		if first := net.ParseIP(ips[0]); first != nil && first.To4() != nil {
			if info, err := netx.AnalyzeIPv4(ips[0]); err == nil {
				detail.Set("首个IP作用域", info.Scope)
				detail.Set("首个IP类别", info.ClassName)
			}
		} else {
			detail.Set("首个IP类型", netx.IPv6Type(ips[0]))
		}
	}
	if ttl != "" {
		detail.Set("TTL", ttl+" 秒")
	}
	if len(chain) == 0 {
		chain = []string{"（无 CNAME，直接解析）"}
	}
	if len(ips) == 0 {
		detail.Set("提示", "未解析到任何 IP，请确认域名拼写或改用其他解析服务")
	}

	return map[string]any{"ips": ips, "chain": chain, "detail": detail}, nil
}
