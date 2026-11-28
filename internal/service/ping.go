package service

import (
	"context"
	"fmt"
	"net"
	"os"
	"strings"
	"time"

	"golang.org/x/net/icmp"
	"golang.org/x/net/ipv4"
	"golang.org/x/net/ipv6"
	"mycloud-tools-admin/internal/resp"
)

const (
	icmpProtocolIPv4 = 1
	icmpProtocolIPv6 = 58
	echoPayloadText  = "cloudtools-ping"
)

type pingProbe struct {
	mode     string // ICMP（特权） / ICMP（UDP） / TCP 连接
	network  string // ip4:icmp / udp4 / ip6:icmp / udp6
	protocol int
}

// Ping 依次尝试特权 ICMP、非特权 ICMP，最后退化为 TCP 连接探测。
func (s *Services) Ping(ctx context.Context, target string, count, interval, timeout int) (map[string]any, error) {
	host, _, err := ParseTargetHost(target, 443)
	if err != nil {
		return nil, err
	}
	count = clampInt(count, 1, 20)
	interval = clampInt(interval, 100, 5000)
	timeout = clampInt(timeout, 500, 20000)
	deadline := time.Duration(timeout) * time.Millisecond

	if err = s.GuardHost(ctx, host); err != nil {
		return nil, err
	}

	ip, isV6, err := s.resolvePingTarget(ctx, host)
	if err != nil {
		return nil, err
	}

	probe := pickProbe(isV6)
	conn, network, connErr := openICMP(probe)
	if connErr == nil {
		defer conn.Close()
		probe.network = network
		return s.runICMPPing(ctx, conn, probe, host, ip, count, interval, deadline), nil
	}

	fallback := tcpProbe(isV6)
	result := s.runTCPPing(ctx, fallback, host, ip, count, interval, deadline)
	result["note"] = fmt.Sprintf(
		"未能创建 ICMP 套接字（%v），已退化为 TCP 连接探测：数值是三次握手耗时，不含 ICMP 语义，也不返回 TTL。\n"+
			"要获得真实 ping 结果，请以管理员/root 身份运行本服务；Linux 还可通过 sysctl -w net.ipv4.ping_group_range=\"0 2147483647\" 放开非特权 ICMP。",
		connErr,
	)
	result["summary"].(*resp.KV).Set("探测方式", fallback.mode+"（ICMP 不可用）")
	return result, nil
}

func (s *Services) resolvePingTarget(ctx context.Context, host string) (string, bool, error) {
	if ip := net.ParseIP(host); ip != nil {
		return ip.String(), ip.To4() == nil, nil
	}
	resolveCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	ips, err := net.DefaultResolver.LookupIPAddr(resolveCtx, host)
	if err != nil {
		return "", false, resp.BadParam("无法解析目标地址 %s：%v", host, err)
	}
	var v4, v6 string
	for _, entry := range ips {
		if entry.IP.To4() != nil {
			if v4 == "" {
				v4 = entry.IP.String()
			}
			continue
		}
		if v6 == "" {
			v6 = entry.IP.String()
		}
	}
	if v4 != "" {
		return v4, false, nil
	}
	if v6 != "" {
		return v6, true, nil
	}
	return "", false, resp.BadParam("目标地址 %s 未解析到可用 IP", host)
}

func pickProbe(isV6 bool) pingProbe {
	if isV6 {
		return pingProbe{mode: "ICMPv6（特权）", network: "ip6:icmp", protocol: icmpProtocolIPv6}
	}
	return pingProbe{mode: "ICMP（特权）", network: "ip4:icmp", protocol: icmpProtocolIPv4}
}

// tcpProbe 是 ICMP 不可用时的退化方案。
func tcpProbe(isV6 bool) pingProbe {
	network := "tcp4"
	if isV6 {
		network = "tcp6"
	}
	return pingProbe{mode: "TCP 连接", network: network}
}

func openICMP(probe pingProbe) (*icmp.PacketConn, string, error) {
	local := "0.0.0.0"
	if probe.protocol == icmpProtocolIPv6 {
		local = "::"
	}
	conn, err := icmp.ListenPacket(probe.network, local)
	if err == nil {
		return conn, probe.network, nil
	}
	// Linux 允许非特权 ICMP（udp4/udp6），Windows 与 macOS 需要特权套接字。
	udpNetwork := "udp4"
	if probe.protocol == icmpProtocolIPv6 {
		udpNetwork = "udp6"
	}
	udpConn, udpErr := icmp.ListenPacket(udpNetwork, local)
	if udpErr != nil {
		return nil, "", fmt.Errorf("%s: %w", probe.network, err)
	}
	return udpConn, udpNetwork, nil
}

func (s *Services) runICMPPing(ctx context.Context, conn *icmp.PacketConn, probe pingProbe, host, ip string, count, interval int, deadline time.Duration) map[string]any {
	id := os.Getpid() & 0xffff
	privileged := strings.HasPrefix(probe.network, "ip")
	latencies := make([]float64, 0, count)
	ttls := make([]int, 0, count)
	rows := make([]map[string]any, 0, count)

	for seq := 1; seq <= count; seq++ {
		if ctx.Err() != nil {
			break
		}
		sentAt := time.Now()
		rtt, ttl, status, _ := sendEcho(ctx, conn, probe, ip, id, seq, privileged, sentAt, deadline)
		row := map[string]any{
			"seq":    fmt.Sprint(seq),
			"status": status,
			"ms":     "-",
			"time":   sentAt.In(s.Cfg.Timezone).Format("15:04:05"),
		}
		if ttl > 0 {
			row["status"] = fmt.Sprintf("%s（TTL %d）", status, ttl)
		}
		if rtt >= 0 {
			row["ms"] = fmt.Sprintf("%.2f ms", rtt)
			latencies = append(latencies, rtt)
			if ttl > 0 {
				ttls = append(ttls, ttl)
			}
		}
		rows = append(rows, row)
		if seq < count {
			select {
			case <-ctx.Done():
			case <-time.After(time.Duration(interval) * time.Millisecond):
			}
		}
	}

	mode := "ICMP（UDP 套接字）"
	if privileged {
		mode = "ICMP（特权套接字）"
	}
	if probe.protocol == icmpProtocolIPv6 {
		mode = strings.Replace(mode, "ICMP", "ICMPv6", 1)
	}
	return buildPingResult(host, ip, mode, count, rows, latencies, ttls, icmpNote(host, mode, ttls))
}

// sendEcho 发送一个 ICMP Echo 请求并等待匹配的应答，返回 (rtt毫秒, TTL, 状态, 备注)。
func sendEcho(
	ctx context.Context,
	conn *icmp.PacketConn,
	probe pingProbe,
	ip string,
	id, seq int,
	privileged bool,
	sentAt time.Time,
	deadline time.Duration,
) (float64, int, string, string) {
	body := &icmp.Echo{ID: id, Seq: seq, Data: []byte(echoPayloadText)}
	message := icmp.Message{Code: 0, Body: body}
	if probe.protocol == icmpProtocolIPv6 {
		message.Type = ipv6.ICMPTypeEchoRequest
	} else {
		message.Type = ipv4.ICMPTypeEcho
	}
	packet, err := message.Marshal(nil)
	if err != nil {
		return -1, 0, "失败", err.Error()
	}

	var dst net.Addr = &net.IPAddr{IP: net.ParseIP(ip)}
	if !privileged {
		dst = &net.UDPAddr{IP: net.ParseIP(ip)}
	}
	if _, err = conn.WriteTo(packet, dst); err != nil {
		return -1, 0, "失败", err.Error()
	}

	buffer := make([]byte, 1500)
	for {
		remaining := deadline - time.Since(sentAt)
		if remaining <= 0 {
			return -1, 0, "超时", ""
		}
		if err = conn.SetReadDeadline(time.Now().Add(remaining)); err != nil {
			return -1, 0, "失败", err.Error()
		}
		length, peer, err := conn.ReadFrom(buffer)
		if err != nil {
			if isTimeoutErr(err) {
				return -1, 0, "超时", ""
			}
			return -1, 0, "失败", err.Error()
		}
		payload := buffer[:length]
		ttl := 0
		if probe.protocol == icmpProtocolIPv4 && length >= 20 && payload[0]&0xF0 == 0x40 {
			if header, headerErr := ipv4.ParseHeader(payload); headerErr == nil {
				ttl = header.TTL
				payload = payload[header.Len:]
			}
		}
		reply, err := icmp.ParseMessage(probe.protocol, payload)
		if err != nil {
			continue
		}
		if !isEchoReply(reply.Type, probe.protocol) {
			continue
		}
		echo, ok := reply.Body.(*icmp.Echo)
		if !ok {
			continue
		}
		if privileged && echo.ID != id {
			continue
		}
		if echo.Seq != seq {
			continue
		}
		rtt := float64(time.Since(sentAt).Microseconds()) / 1000
		_ = peer
		return rtt, ttl, "成功", ""
	}
}

func isEchoReply(kind icmp.Type, protocol int) bool {
	if protocol == icmpProtocolIPv6 {
		return kind == ipv6.ICMPTypeEchoReply
	}
	return kind == ipv4.ICMPTypeEchoReply
}

func isTimeoutErr(err error) bool {
	if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
		return true
	}
	return strings.Contains(err.Error(), "timeout") || strings.Contains(err.Error(), "deadline")
}

func (s *Services) runTCPPing(ctx context.Context, probe pingProbe, host, ip string, count, interval int, deadline time.Duration) map[string]any {
	latencies := make([]float64, 0, count)
	rows := make([]map[string]any, 0, count)
	dialer := &net.Dialer{Timeout: deadline}
	address := net.JoinHostPort(ip, "443")

	for seq := 1; seq <= count; seq++ {
		if ctx.Err() != nil {
			break
		}
		sentAt := time.Now()
		start := time.Now()
		conn, err := dialer.DialContext(ctx, probe.network, address)
		status := "成功"
		rtt := float64(time.Since(start).Microseconds()) / 1000
		if err != nil {
			status = ternary(isTimeoutErr(err), "超时", "失败")
			rtt = -1
		} else {
			conn.Close()
			latencies = append(latencies, rtt)
		}
		row := map[string]any{
			"seq":    fmt.Sprint(seq),
			"status": status,
			"ms":     "-",
			"time":   sentAt.In(s.Cfg.Timezone).Format("15:04:05"),
		}
		if rtt >= 0 {
			row["ms"] = fmt.Sprintf("%.2f ms", rtt)
		}
		rows = append(rows, row)
		if seq < count {
			select {
			case <-ctx.Done():
			case <-time.After(time.Duration(interval) * time.Millisecond):
			}
		}
	}

	return buildPingResult(host, ip, probe.mode, count, rows, latencies, nil, "")
}

func buildPingResult(host, ip, mode string, count int, rows []map[string]any, latencies []float64, ttls []int, extraNote string) map[string]any {
	success := len(latencies)
	loss := 0.0
	if count > 0 {
		loss = float64(count-success) / float64(count) * 100
	}
	minText, avgText, maxText, jitterText := "-", "-", "-", "-"
	avgTTL := "-"
	if success > 0 {
		minValue, maxValue := latencies[0], latencies[0]
		sum := 0.0
		for _, value := range latencies {
			sum += value
			if value < minValue {
				minValue = value
			}
			if value > maxValue {
				maxValue = value
			}
		}
		avg := sum / float64(success)
		minText = fmt.Sprintf("%.2f ms", minValue)
		maxText = fmt.Sprintf("%.2f ms", maxValue)
		avgText = fmt.Sprintf("%.2f ms", avg)
		jitterText = fmt.Sprintf("%.2f ms", maxValue-minValue)
	}
	if len(ttls) > 0 {
		sum := 0
		for _, value := range ttls {
			sum += value
		}
		avgTTL = fmt.Sprint(sum / len(ttls))
	}

	summary := resp.NewKV()
	summary.Set("目标", host)
	summary.Set("探测地址", ip)
	summary.Set("探测方式", mode)
	summary.Set("发送次数", fmt.Sprint(count))
	summary.Set("成功次数", fmt.Sprint(success))
	summary.Set("丢包率", fmt.Sprintf("%.1f%%", loss))
	summary.Set("最小延迟", minText)
	summary.Set("平均延迟", avgText)
	summary.Set("最大延迟", maxText)
	summary.Set("抖动", jitterText)
	summary.Set("平均 TTL", avgTTL)

	note := extraNote
	if note == "" {
		note = icmpNote(host, mode, ttls)
	}
	return map[string]any{"summary": summary, "table": rows, "note": note}
}

func icmpNote(host, mode string, ttls []int) string {
	var builder strings.Builder
	fmt.Fprintf(&builder, "探测方式：%s\n", mode)
	fmt.Fprintf(&builder, "目标：%s\n", host)
	if len(ttls) > 0 {
		fmt.Fprintf(&builder, "TTL：%d（每经过一跳路由器减 1，可粗略推算路径跳数）\n", ttls[0])
		builder.WriteString(hopHint(ttls[0]))
	} else if strings.HasPrefix(mode, "ICMP") {
		builder.WriteString("TTL：未获取（使用非特权 UDP ICMP 套接字时内核不回传 IP 头）\n")
	}
	builder.WriteString("\n说明：数值为服务端发出的 ICMP Echo 往返时延，与浏览器本地 ping 无关；丢包率反映的是服务端到目标之间的链路质量。\n")
	builder.WriteString("若全部超时，通常是目标禁 ping（防火墙丢弃 ICMP）而非不可达，可改用 http-header-lookup 或 dns-lookup 验证。")
	return builder.String()
}

func hopHint(ttl int) string {
	switch {
	case ttl <= 1:
		return "推断：目标与本机处于同一链路（1 跳）。\n"
	case ttl <= 32:
		return fmt.Sprintf("推断：初始 TTL 可能为 64（Linux/macOS），途经约 %d 跳。\n", 64-ttl)
	case ttl <= 64:
		return fmt.Sprintf("推断：初始 TTL 可能为 128（Windows），途经约 %d 跳。\n", 128-ttl)
	default:
		return fmt.Sprintf("推断：初始 TTL 可能为 255（网络设备），途经约 %d 跳。\n", 255-ttl)
	}
}

func clampInt(value, min, max int) int {
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}
