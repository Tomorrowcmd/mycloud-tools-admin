package service

import (
	"context"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"math/big"
	"net"
	"net/url"
	"strings"
	"time"

	"mycloud-tools-admin/internal/resp"
)

// tlsVersions 用于探测站点支持的全部 TLS 版本。
var tlsVersions = []struct {
	name    string
	version uint16
}{
	{"TLS 1.3", tls.VersionTLS13},
	{"TLS 1.2", tls.VersionTLS12},
	{"TLS 1.1", tls.VersionTLS11},
	{"TLS 1.0", tls.VersionTLS10},
}

// CheckSSL 建立真实 TLS 连接读取证书链、SAN、有效期与协议版本。
// 等价于后端的 openssl s_client -connect host:443 -servername host。
func (s *Services) CheckSSL(ctx context.Context, rawURL string, timeout time.Duration) (map[string]any, error) {
	text, err := NormalizeURL(rawURL)
	if err != nil {
		return nil, err
	}
	parsed, _ := url.Parse(text)
	host := parsed.Hostname()
	port := parsed.Port()
	defaultPort := port == ""
	if defaultPort {
		if parsed.Scheme == "https" {
			port = "443"
		} else {
			port = "80"
		}
	}
	isHTTPS := parsed.Scheme == "https"

	portNumber := atoiDefault(port, 0)
	if portNumber < 1 || portNumber > 65535 {
		return nil, resp.OutOfRange("端口超出 1-65535：%s", port)
	}
	if err = s.GuardHost(ctx, host); err != nil {
		return nil, err
	}

	timeout = clampDuration(timeout, time.Second, 20*time.Second)
	address := host + ":" + port

	summary := resp.NewKV()
	summary.Set("站点", parsed.Host)
	summary.Set("协议", ternary(isHTTPS, "HTTPS", "HTTP（不安全）"))
	summary.Set("端口", port)

	checklist := []map[string]any{
		{
			"item":   "是否使用 HTTPS",
			"result": ternary(isHTTPS, "是", "否"),
			"note":   ternary(isHTTPS, "连接已加密", "明文传输，建议强制跳转 HTTPS"),
		},
		{
			"item":   "端口是否为默认",
			"result": ternary(defaultPort, "是", "否"),
			"note":   ternary(defaultPort, fmt.Sprintf("使用默认端口 %s", port), "非默认端口需确认防火墙与证书 SAN"),
		},
	}

	if !isHTTPS {
		summary.Set("可达性", "未探测")
		summary.Set("握手耗时", "-")
		summary.Set("证书数据", "目标为 HTTP 地址")
		checklist = append(checklist, map[string]any{
			"item":   "站点可达性",
			"result": "未探测",
			"note":   "http:// 地址不会建立 TLS 连接，无法读取证书",
		})
		return map[string]any{
			"summary":   summary,
			"checklist": checklist,
			"note":      "目标不是 HTTPS 地址，服务端未建立 TLS 连接。请填写 https:// 开头的地址后重试。",
		}, nil
	}

	dialCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	started := time.Now()
	conn, state, verifyErr := dialTLS(dialCtx, address, host, timeout)
	cost := time.Since(started)

	if conn == nil {
		summary.Set("可达性", "不可达")
		summary.Set("握手耗时", fmt.Sprintf("%.1f ms", float64(cost.Microseconds())/1000))
		summary.Set("证书数据", "握手失败")
		checklist = append(checklist, map[string]any{
			"item":   "站点可达性",
			"result": "不可达",
			"note":   "TLS 握手失败：" + describeErr(verifyErr),
		})
		return map[string]any{
			"summary":   summary,
			"checklist": checklist,
			"note": fmt.Sprintf(
				"无法与 %s 建立 TLS 连接：%v\n可能原因：域名未解析、端口未开放、防火墙拦截、服务端只支持 SNI 不匹配的证书，或服务端已下线。\n可将 timeout 调大后重试，或先用 ping-test / dns-lookup 排查网络层。",
				address, verifyErr,
			),
		}, nil
	}
	defer conn.Close()

	summary.Set("可达性", "可达")
	summary.Set("握手耗时", fmt.Sprintf("%.1f ms", float64(cost.Microseconds())/1000))
	summary.Set("TLS 版本", versionName(state.Version))
	summary.Set("加密套件", tls.CipherSuiteName(state.CipherSuite))
	summary.Set("证书链层数", fmt.Sprintf("%d 层", len(state.PeerCertificates)))
	summary.Set("SNI", host)

	// 证书链第一张是服务端自己的叶子证书，后续为中间证书
	leaf := state.PeerCertificates[0]
	now := s.Now()
	notBefore := leaf.NotBefore.In(now.Location())
	notAfter := leaf.NotAfter.In(now.Location())
	remaining := notAfter.Sub(now)
	remainingDays := int(remaining.Hours() / 24)

	summary.Set("证书主体", subjectText(leaf))
	summary.Set("颁发者", issuerText(leaf))
	summary.Set("有效期起", notBefore.Format("2006-01-02 15:04:05"))
	summary.Set("有效期止", notAfter.Format("2006-01-02 15:04:05"))
	summary.Set("剩余天数", fmt.Sprintf("%d 天", remainingDays))
	summary.Set("SAN 条目", fmt.Sprintf("%d 个", len(leaf.DNSNames)+len(leaf.IPAddresses)))

	validText, validNote := validityVerdict(leaf, host, now, verifyErr)
	checklist = append(checklist,
		map[string]any{"item": "站点可达性", "result": "可达", "note": fmt.Sprintf("TLS 握手耗时 %.1f ms", float64(cost.Microseconds())/1000)},
		map[string]any{"item": "证书颁发者", "result": issuerText(leaf), "note": "由服务端证书链读取，等同 openssl 的 issuer 字段"},
		map[string]any{
			"item":   "有效期起止",
			"result": fmt.Sprintf("%s ~ %s", notBefore.Format("2006-01-02"), notAfter.Format("2006-01-02")),
			"note":   fmt.Sprintf("剩余 %d 天（%.1f 小时）", remainingDays, remaining.Hours()),
		},
		map[string]any{"item": "SAN 域名列表", "result": sanText(leaf), "note": "subjectAltName 决定证书可用于哪些域名"},
		map[string]any{
			"item":   "TLS 版本与加密套件",
			"result": fmt.Sprintf("%s / %s", versionName(state.Version), tls.CipherSuiteName(state.CipherSuite)),
			"note":   fmt.Sprintf("服务端支持的版本：%s", strings.Join(supportedVersions(ctx, host, port, timeout), "、")),
		},
		map[string]any{
			"item":   "证书链完整性",
			"result": chainResultText(verifyErr, len(state.PeerCertificates)),
			"note":   chainResultNote(verifyErr, state),
		},
		map[string]any{"item": "证书是否有效", "result": validText, "note": validNote},
		map[string]any{"item": "公钥与签名算法", "result": fmt.Sprintf("%s / %s", publicKeyText(leaf), leaf.SignatureAlgorithm.String()), "note": "公钥长度与签名摘要算法"},
		map[string]any{"item": "证书序列号", "result": serialText(leaf.SerialNumber), "note": "可用于在 CA  transparency log 中检索该证书"},
	)

	return map[string]any{
		"summary":   summary,
		"checklist": checklist,
		"note":      buildSSLNote(host, address, leaf, remainingDays, verifyErr, state),
	}, nil
}

// dialTLS 以 InsecureSkipVerify 方式握手，确保过期或自签名证书也能读出内容；
// 校验结论单独通过 x509 验证链得出，避免「读不到证书」和「证书不合法」混为一谈。
func dialTLS(ctx context.Context, address, serverName string, timeout time.Duration) (*tls.Conn, tls.ConnectionState, error) {
	dialer := &net.Dialer{Timeout: timeout}
	raw, err := dialer.DialContext(ctx, "tcp", address)
	if err != nil {
		return nil, tls.ConnectionState{}, err
	}
	// ServerName 即 SNI，同一 IP 部署多张证书时由它决定服务端返回哪一张
	conn := tls.Client(raw, &tls.Config{ServerName: serverName, InsecureSkipVerify: true})
	if err = conn.HandshakeContext(ctx); err != nil {
		raw.Close()
		return nil, tls.ConnectionState{}, err
	}
	state := conn.ConnectionState()
	if len(state.PeerCertificates) == 0 {
		conn.Close()
		return nil, state, fmt.Errorf("服务端未返回证书")
	}

	roots, poolErr := x509.SystemCertPool()
	verifyErr := verifyChain(state.PeerCertificates[0], state.PeerCertificates[1:], serverName, roots, poolErr)
	return conn, state, verifyErr
}

// verifyChain 用系统根证书库手动重建信任链，独立于握手过程得出校验结论。
func verifyChain(leaf *x509.Certificate, intermediates []*x509.Certificate, serverName string, roots *x509.CertPool, poolErr error) error {
	if poolErr != nil {
		return fmt.Errorf("读取系统根证书失败：%w", poolErr)
	}
	// 服务端一般不下发根证书，这里只把中间证书组池，供构建证书路径使用
	inter := x509.NewCertPool()
	for _, cert := range intermediates {
		inter.AddCert(cert)
	}
	_, err := leaf.Verify(x509.VerifyOptions{
		DNSName:       serverName,
		Intermediates: inter,
		Roots:         roots,
		CurrentTime:   time.Now(),
	})
	return err
}

// supportedVersions 逐个尝试固定 TLS 版本，得到服务端支持的版本清单。
func supportedVersions(ctx context.Context, host, port string, timeout time.Duration) []string {
	out := make([]string, 0, len(tlsVersions))
	for _, item := range tlsVersions {
		probeCtx, cancel := context.WithTimeout(ctx, timeout)
		conn, err := (&net.Dialer{Timeout: timeout}).DialContext(probeCtx, "tcp", host+":"+port)
		if err != nil {
			cancel()
			continue
		}
		// Min/MaxVersion 设为同一值即锁定单一版本，逐个探测得到支持清单
		tlsConn := tls.Client(conn, &tls.Config{
			ServerName:         host,
			InsecureSkipVerify: true,
			MinVersion:         item.version,
			MaxVersion:         item.version,
		})
		if err = tlsConn.HandshakeContext(probeCtx); err == nil {
			out = append(out, item.name)
		}
		tlsConn.Close()
		cancel()
	}
	if len(out) == 0 {
		return []string{"探测失败"}
	}
	return out
}

// versionName 把 TLS 协议版本常量转成可读名称。
func versionName(version uint16) string {
	for _, item := range tlsVersions {
		if item.version == version {
			return item.name
		}
	}
	switch version {
	case tls.VersionSSL30:
		return "SSL 3.0"
	case tls.VersionTLS13 + 1:
		return "未知（更高版本）"
	default:
		return fmt.Sprintf("未知（0x%04x）", version)
	}
}

// subjectText 拼出证书主体的 CN 与组织名展示文本。
func subjectText(cert *x509.Certificate) string {
	parts := make([]string, 0, 2)
	if cert.Subject.CommonName != "" {
		parts = append(parts, "CN="+cert.Subject.CommonName)
	}
	if org := strings.Join(cert.Subject.Organization, "/"); org != "" {
		parts = append(parts, "O="+org)
	}
	if len(parts) == 0 {
		return cert.Subject.String()
	}
	return strings.Join(parts, ", ")
}

// issuerText 拼出颁发者的 CN（附组织名）展示文本。
func issuerText(cert *x509.Certificate) string {
	if cert.Issuer.CommonName == "" {
		return cert.Issuer.String()
	}
	if org := strings.Join(cert.Issuer.Organization, "/"); org != "" {
		return fmt.Sprintf("%s（%s）", cert.Issuer.CommonName, org)
	}
	return cert.Issuer.CommonName
}

// sanText 汇总 SAN 中的域名、IP、邮箱与 URI，条目过多时截断展示。
func sanText(cert *x509.Certificate) string {
	entries := make([]string, 0, len(cert.DNSNames)+len(cert.IPAddresses)+len(cert.EmailAddresses))
	entries = append(entries, cert.DNSNames...)
	for _, ip := range cert.IPAddresses {
		entries = append(entries, "IP:"+ip.String())
	}
	entries = append(entries, cert.EmailAddresses...)
	for _, uri := range cert.URIs {
		entries = append(entries, "URI:"+uri.String())
	}
	if len(entries) == 0 {
		if cert.Subject.CommonName != "" {
			return "无 SAN（仅 CN=" + cert.Subject.CommonName + "）"
		}
		return "无"
	}
	const limit = 8
	if len(entries) > limit {
		return strings.Join(entries[:limit], ", ") + fmt.Sprintf(" 等 %d 项", len(entries))
	}
	return strings.Join(entries, ", ")
}

// publicKeyText 按公钥类型输出算法名称与密钥长度。
func publicKeyText(cert *x509.Certificate) string {
	switch key := cert.PublicKey.(type) {
	case *rsa.PublicKey:
		return fmt.Sprintf("RSA %d 位", key.N.BitLen())
	case *ecdsa.PublicKey:
		return fmt.Sprintf("ECDSA %s", key.Curve.Params().Name)
	case ed25519.PublicKey:
		return fmt.Sprintf("Ed25519 %d 位", len(key)*8)
	default:
		return cert.PublicKeyAlgorithm.String()
	}
}

// serialText 把证书序列号格式化为两字符一组、冒号分隔的十六进制（与 openssl 展示一致）。
func serialText(serial *big.Int) string {
	if serial == nil {
		return "-"
	}
	text := strings.ToUpper(serial.Text(16))
	// 奇数位时补零，保证能按字节两两分组
	if len(text)%2 != 0 {
		text = "0" + text
	}
	groups := make([]string, 0, len(text)/2)
	for i := 0; i < len(text); i += 2 {
		groups = append(groups, text[i:i+2])
	}
	return strings.Join(groups, ":")
}

// validityVerdict 综合有效期与链校验错误，给出证书有效性的最终结论。
func validityVerdict(cert *x509.Certificate, host string, now time.Time, verifyErr error) (string, string) {
	if now.Before(cert.NotBefore) {
		return "尚未生效", fmt.Sprintf("证书生效时间为 %s", cert.NotBefore.Format("2006-01-02 15:04:05"))
	}
	if now.After(cert.NotAfter) {
		return "已过期", fmt.Sprintf("证书已于 %s 过期", cert.NotAfter.Format("2006-01-02 15:04:05"))
	}
	if verifyErr == nil {
		return "有效", "证书在有效期内且通过了系统根证书链校验"
	}
	// x509 校验错误没有类型化常量，只能按错误文本归类
	// x509 校验错误没有类型化常量，只能按错误文本归类
	message := verifyErr.Error()
	switch {
	case strings.Contains(message, "certificate signed by unknown authority"):
		return "不受信任", "签发机构不在系统根证书库中，常见于自签名证书、私有 CA 或服务端未下发中间证书"
	case strings.Contains(message, "hostname"):
		return "域名不匹配", fmt.Sprintf("证书 SAN/CN 不包含 %s", host)
	case strings.Contains(message, "x509: certificate has expired"):
		return "已过期", message
	default:
		return "校验失败", message
	}
}

// chainResultText 输出证书链完整性的结论短语。
func chainResultText(verifyErr error, depth int) string {
	if verifyErr == nil {
		return fmt.Sprintf("完整（%d 级）", depth)
	}
	return "校验未通过"
}

// chainResultNote 逐层列出证书链中每级证书的颁发者，便于定位断链位置。
func chainResultNote(verifyErr error, state tls.ConnectionState) string {
	names := make([]string, 0, len(state.PeerCertificates))
	for i, cert := range state.PeerCertificates {
		label := "叶子证书"
		if i > 0 {
			label = fmt.Sprintf("第 %d 级中间证书", i)
		}
		if cert.IsCA && i == len(state.PeerCertificates)-1 {
			label = "根/自签名证书"
		}
		names = append(names, fmt.Sprintf("%s：%s", label, issuerText(cert)))
	}
	text := strings.Join(names, "；")
	if verifyErr != nil {
		text += "。校验失败原因：" + verifyErr.Error()
	}
	return text
}

// buildSSLNote 汇总证书详情、链校验结果与处置建议，生成给用户的完整说明文本。
func buildSSLNote(host, address string, leaf *x509.Certificate, remainingDays int, verifyErr error, state tls.ConnectionState) string {
	var builder strings.Builder
	fmt.Fprintf(&builder, "目标：%s（SNI=%s）\n", address, host)
	fmt.Fprintf(&builder, "协商结果：%s / %s\n", versionName(state.Version), tls.CipherSuiteName(state.CipherSuite))
	fmt.Fprintf(&builder, "证书主体：%s\n", subjectText(leaf))
	fmt.Fprintf(&builder, "颁发机构：%s\n", issuerText(leaf))
	fmt.Fprintf(&builder, "有效期：%s ~ %s（剩余 %d 天）\n",
		leaf.NotBefore.Format("2006-01-02 15:04:05"), leaf.NotAfter.Format("2006-01-02 15:04:05"), remainingDays)
	fmt.Fprintf(&builder, "SAN：%s\n", sanText(leaf))
	fmt.Fprintf(&builder, "公钥：%s，签名算法：%s\n", publicKeyText(leaf), leaf.SignatureAlgorithm.String())
	fmt.Fprintf(&builder, "序列号：%s\n", serialText(leaf.SerialNumber))

	if verifyErr != nil {
		fmt.Fprintf(&builder, "\n链校验结果：未通过 —— %s\n", verifyErr.Error())
	} else {
		builder.WriteString("\n链校验结果：通过（可在系统根证书库中构建完整信任链）\n")
	}

	if remainingDays < 0 {
		builder.WriteString("\n处置建议：证书已过期，浏览器会直接拦截，请立即续期并重新部署。\n")
	} else if remainingDays <= 30 {
		fmt.Fprintf(&builder, "\n处置建议：证书仅剩 %d 天到期，请尽快续期；Let's Encrypt 一般在到期前 30 天自动续签，需检查自动续签任务是否正常。\n", remainingDays)
	} else {
		fmt.Fprintf(&builder, "\n处置建议：证书状态正常，建议将到期监控阈值设为 30 天。\n")
	}

	if state.Version < tls.VersionTLS12 {
		builder.WriteString("安全提示：站点仍在协商 TLS 1.2 以下版本，主流浏览器已弃用，建议在服务端关闭 TLS 1.0/1.1。\n")
	}

	builder.WriteString("\nPEM（叶子证书）：\n")
	builder.WriteString(pemEncode(leaf.Raw))
	return builder.String()
}

// pemEncode 把 DER 编码的证书转为 PEM 文本。
func pemEncode(raw []byte) string {
	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: raw}))
}

// atoiDefault 将纯数字字符串转成 int，含非数字或结果为 0 时返回默认值。
func atoiDefault(text string, def int) int {
	value := 0
	for _, char := range text {
		if char < '0' || char > '9' {
			return def
		}
		value = value*10 + int(char-'0')
	}
	if value == 0 {
		return def
	}
	return value
}

// clampDuration 把时长限制在 [min, max] 区间，非正值直接取 min。
func clampDuration(value, min, max time.Duration) time.Duration {
	if value <= 0 {
		return min
	}
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}

// ternary 字符串版三目运算，简化展示文案的拼接。
func ternary(condition bool, whenTrue, whenFalse string) string {
	if condition {
		return whenTrue
	}
	return whenFalse
}

// describeErr 把 nil 错误转成占位文案，避免展示空字符串。
func describeErr(err error) string {
	if err == nil {
		return "未知错误"
	}
	return err.Error()
}
