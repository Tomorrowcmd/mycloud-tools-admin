package service

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"mycloud-tools-admin/internal/resp"
)

// maxRedirects 限制重定向跟随层数以防循环；maxBodyDrain 限制响应体排空量；
// proxyUserAgent 标识后端代理身份。
const (
	maxRedirects   = 8
	maxBodyDrain   = 64 << 10
	proxyUserAgent = "Mozilla/5.0 (compatible; CloudToolsBackend/1.0; +https://github.com/)"
)

// redirectHop 记录重定向链中的一跳：来源 URL、状态码与 Location。
type redirectHop struct {
	URL      string
	Status   int
	Location string
}

// FetchHeaders 由服务端代理发起请求，返回完整响应头与重定向链。
// 浏览器受 CORS 限制只能读到 Access-Control-Expose-Headers 暴露的字段，这里没有该限制。
func (s *Services) FetchHeaders(ctx context.Context, rawURL, method, headersText string) (map[string]any, error) {
	target, err := NormalizeURL(rawURL)
	if err != nil {
		return nil, err
	}
	parsed, _ := url.Parse(target)
	if err = s.GuardHost(ctx, parsed.Hostname()); err != nil {
		return nil, err
	}

	method = strings.ToUpper(strings.TrimSpace(method))
	if method != "GET" && method != "HEAD" {
		method = "GET"
	}

	var remoteIP string
	var tlsState tls.ConnectionState
	var hasTLS bool
	dialer := &net.Dialer{Timeout: s.Cfg.UpstreamTimeout, KeepAlive: 15 * time.Second}

	hops := make([]redirectHop, 0, maxRedirects+1)
	client := &http.Client{
		Timeout: s.Cfg.UpstreamTimeout,
		Transport: &http.Transport{
			DialContext: func(dialCtx context.Context, network, address string) (net.Conn, error) {
				conn, dialErr := dialer.DialContext(dialCtx, network, address)
				if dialErr == nil {
					// 在拨号回调里记录实际连接到的服务端 IP，用于结果展示
					if host, _, splitErr := net.SplitHostPort(address); splitErr == nil {
						remoteIP = host
					}
				}
				return conn, dialErr
			},
			TLSHandshakeTimeout:   s.Cfg.UpstreamTimeout,
			ResponseHeaderTimeout: s.Cfg.UpstreamTimeout,
			TLSClientConfig: &tls.Config{
				// 探测工具需要能看到证书异常站点的响应头，因此不校验；结论单独写在说明里。
				InsecureSkipVerify: true,
			},
			DisableCompression: true,
		},
		// CheckRedirect 在每次跟随重定向前被调用：这里记录每一跳形成重定向链，
		// 并阻止重定向进入内网地址（SSRF 防护）
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			// 超过层数上限时停止跟随，返回最后一跳的响应而不是报错
			if len(via) > maxRedirects {
				return http.ErrUseLastResponse
			}
			if previous := via[len(via)-1]; previous.Response != nil {
				hops = append(hops, redirectHop{
					URL:      previous.URL.String(),
					Status:   previous.Response.StatusCode,
					Location: previous.Response.Header.Get("Location"),
				})
			}
			if host := req.URL.Hostname(); !s.Cfg.AllowPrivateTargets {
				if ips, lookupErr := net.DefaultResolver.LookupIPAddr(req.Context(), host); lookupErr == nil {
					for _, ip := range ips {
						if s.isBlockedIP(ip.IP) {
							return fmt.Errorf("重定向目标 %s 指向内网地址 %s，已中止", host, ip.IP)
						}
					}
				}
			}
			return nil
		},
	}

	request, err := http.NewRequestWithContext(ctx, method, target, nil)
	if err != nil {
		return nil, resp.BadParam("构造请求失败：%v", err)
	}
	request.Header.Set("User-Agent", proxyUserAgent)
	request.Header.Set("Accept", "*/*")
	for name, value := range parseHeaderLines(headersText) {
		request.Header.Set(name, value)
	}

	started := time.Now()
	response, doErr := client.Do(request)
	cost := time.Since(started)

	summary := resp.NewKV()
	summary.Set("请求方法", method)
	summary.Set("请求地址", target)
	rows := make([]map[string]any, 0, 32)

	if doErr != nil {
		summary.Set("最终地址", "-")
		summary.Set("状态码", "请求失败")
		summary.Set("状态文本", "-")
		summary.Set("耗时", fmt.Sprintf("%.1f ms", float64(cost.Microseconds())/1000))
		summary.Set("可读响应头数", "0")
		summary.Set("重定向次数", fmt.Sprint(len(hops)))
		return map[string]any{
			"summary": summary,
			"table":   rows,
			"note":    failureNote(target, cost, hops, doErr),
		}, nil
	}
	defer response.Body.Close()

	if response.TLS != nil {
		hasTLS = true
		tlsState = *response.TLS
	}
	// 限量排空响应体让底层连接可以被复用；完全不读会导致连接无法回收
	_, _ = io.CopyN(io.Discard, response.Body, maxBodyDrain)

	rows = headerRows(response.Header)

	summary.Set("最终地址", response.Request.URL.String())
	summary.Set("状态码", fmt.Sprint(response.StatusCode))
	summary.Set("状态文本", statusTextOf(response))
	summary.Set("HTTP 版本", response.Proto)
	summary.Set("耗时", fmt.Sprintf("%.1f ms", float64(cost.Microseconds())/1000))
	summary.Set("可读响应头数", fmt.Sprint(len(rows)))
	summary.Set("重定向次数", fmt.Sprint(len(hops)))
	if remoteIP != "" {
		if parsedRemote := net.ParseIP(remoteIP); IsFakeIP(parsedRemote) {
			summary.Set("服务端 IP", remoteIP+"（代理 Fake-IP）")
		} else {
			summary.Set("服务端 IP", remoteIP)
		}
	}
	if hasTLS {
		summary.Set("TLS 版本", versionName(tlsState.Version))
		summary.Set("加密套件", tls.CipherSuiteName(tlsState.CipherSuite))
		if len(tlsState.PeerCertificates) > 0 {
			summary.Set("证书主体", subjectText(tlsState.PeerCertificates[0]))
		}
	}
	summary.Set("响应体大小", humanBytes(response.ContentLength))

	return map[string]any{
		"summary": summary,
		"table":   rows,
		"note":    successNote(target, response, cost, hops, hasTLS, tlsState, remoteIP),
	}, nil
}

// parseHeaderLines 把 "名称: 值" 形式的多行文本解析为自定义请求头。
func parseHeaderLines(text string) map[string]string {
	out := map[string]string{}
	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		name, value, found := strings.Cut(trimmed, ":")
		if !found {
			continue
		}
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		out[name] = strings.TrimSpace(value)
	}
	return out
}

// headerRows 把响应头按名称排序转成表格行，同名多值用 " | " 连接。
func headerRows(header http.Header) []map[string]any {
	names := make([]string, 0, len(header))
	for name := range header {
		names = append(names, name)
	}
	sort.Strings(names)
	rows := make([]map[string]any, 0, len(names))
	for _, name := range names {
		rows = append(rows, map[string]any{"name": name, "value": strings.Join(header.Values(name), " | ")})
	}
	return rows
}

// statusTextOf 从 "200 OK" 形式的 Status 中取出原因短语。
func statusTextOf(response *http.Response) string {
	if text := strings.TrimSpace(response.Status); text != "" {
		if _, rest, found := strings.Cut(text, " "); found {
			return rest
		}
		return text
	}
	return http.StatusText(response.StatusCode)
}

// successNote 生成成功时的说明文本：重定向链、TLS 信息与安全头缺失提示。
func successNote(target string, response *http.Response, cost time.Duration, hops []redirectHop, hasTLS bool, state tls.ConnectionState, remoteIP string) string {
	var builder strings.Builder
	fmt.Fprintf(&builder, "服务端代理请求 %s，方法 %s，总耗时 %.1f ms（含 DNS、连接、TLS 与首字节时间）。\n",
		target, response.Request.Method, float64(cost.Microseconds())/1000)
	if remoteIP != "" {
		fmt.Fprintf(&builder, "解析到的服务端 IP：%s\n", remoteIP)
	}
	fmt.Fprintf(&builder, "最终状态：%s %s\n", response.Proto, response.Status)

	if len(hops) > 0 {
		builder.WriteString("\n重定向链：\n")
		for i, hop := range hops {
			fmt.Fprintf(&builder, "%d. %s → %d %s → %s\n", i+1, hop.URL, hop.Status, http.StatusText(hop.Status), hop.Location)
		}
		fmt.Fprintf(&builder, "%d. %s（最终）\n", len(hops)+1, response.Request.URL.String())
	}

	if hasTLS {
		fmt.Fprintf(&builder, "\nTLS：%s / %s\n", versionName(state.Version), tls.CipherSuiteName(state.CipherSuite))
		if len(state.PeerCertificates) > 0 {
			leaf := state.PeerCertificates[0]
			fmt.Fprintf(&builder, "证书：%s，颁发者 %s，有效期至 %s\n",
				subjectText(leaf), issuerText(leaf), leaf.NotAfter.Format("2006-01-02 15:04:05"))
		}
		builder.WriteString("注意：本接口为探测用途，未校验证书有效性，证书问题请用 ssl-cert-check 检查。\n")
	}

	builder.WriteString("\n与浏览器的区别：后端代理不受 CORS 约束，可读取全部响应头，包括 Server、Set-Cookie、Via 等浏览器侧被隐藏的字段。\n")
	if security := response.Header.Get("Strict-Transport-Security"); security == "" && hasTLS {
		builder.WriteString("安全提示：响应缺少 Strict-Transport-Security 头，建议为 HTTPS 站点开启 HSTS。\n")
	}
	if response.Header.Get("X-Content-Type-Options") == "" {
		builder.WriteString("安全提示：响应缺少 X-Content-Type-Options: nosniff。\n")
	}
	if response.Header.Get("Content-Security-Policy") == "" {
		builder.WriteString("安全提示：响应缺少 Content-Security-Policy。\n")
	}
	return builder.String()
}

// failureNote 生成失败时的说明文本，附已发生的重定向与排查建议。
func failureNote(target string, cost time.Duration, hops []redirectHop, err error) string {
	var builder strings.Builder
	fmt.Fprintf(&builder, "服务端代理请求 %s 失败，耗时 %.1f ms。\n", target, float64(cost.Microseconds())/1000)
	if len(hops) > 0 {
		builder.WriteString("已发生的重定向：\n")
		for i, hop := range hops {
			fmt.Fprintf(&builder, "%d. %s → %d → %s\n", i+1, hop.URL, hop.Status, hop.Location)
		}
		builder.WriteString("\n")
	}
	builder.WriteString("错误：" + err.Error() + "\n\n")
	builder.WriteString("常见原因：DNS 解析失败、目标端口未开放、TLS 握手失败、连接或读取超时，或重定向次数超过 " + fmt.Sprint(maxRedirects) + " 次。\n")
	builder.WriteString("可先用 dns-lookup 确认解析结果，再用 ping-test 确认链路可达性。")
	return builder.String()
}

// humanBytes 把字节数转成人类可读单位；负数表示 chunked 传输未声明长度。
func humanBytes(size int64) string {
	if size < 0 {
		return "未声明（chunked）"
	}
	const unit = 1024
	if size < unit {
		return fmt.Sprintf("%d B", size)
	}
	value := float64(size)
	for _, suffix := range []string{"KiB", "MiB", "GiB"} {
		value /= unit
		if value < unit {
			return fmt.Sprintf("%.2f %s", value, suffix)
		}
	}
	return fmt.Sprintf("%.2f TiB", value/unit)
}
