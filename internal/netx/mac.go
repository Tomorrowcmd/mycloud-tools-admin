package netx

import (
	"strings"

	"mycloud-tools-admin/internal/resp"
)

// MAC 输出格式，取值与前端 style 字段一致。
const (
	MACStyleColon = "colon"
	MACStyleDash  = "dash"
	MACStyleDot   = "dot"
	MACStylePlain = "plain"
	MACStyleLower = "lower"
)

// MACStyles 按前端下拉框顺序排列，用于「全部格式」输出。
var MACStyles = []struct {
	Value string
	Name  string
}{
	{MACStyleColon, "冒号分隔"},
	{MACStyleDash, "连字符分隔"},
	{MACStyleDot, "点分（Cisco）"},
	{MACStylePlain, "无分隔"},
	{MACStyleLower, "小写冒号"},
}

// NormalizeMAC 去掉分隔符并统一大写，要求恰好 12 位十六进制。
func NormalizeMAC(input string) (string, error) {
	var builder strings.Builder
	// 只保留十六进制字符：冒号、连字符、点等分隔符一次剥净，
	// 使 AA:BB:CC:DD:EE:FF、AA-BB-…、AABB.CCDD.EEFF 等格式都能统一解析
	for _, r := range input {
		if (r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F') {
			builder.WriteRune(r)
		}
	}
	// 统一转大写，与 OUI 库的大写前缀及各输出格式保持一致
	clean := strings.ToUpper(builder.String())
	if len(clean) != 12 {
		return "", resp.BadParam("MAC 地址应为 12 位十六进制，当前 %d 位", len(clean))
	}
	return clean, nil
}

// FormatMAC 按指定风格输出 MAC 地址。
func FormatMAC(clean, style string) string {
	switch style {
	case MACStyleDash:
		return strings.Join(macPairs(clean, 2), "-")
	case MACStyleDot:
		return strings.Join(macPairs(clean, 4), ".")
	case MACStylePlain:
		return clean
	case MACStyleLower:
		return strings.ToLower(strings.Join(macPairs(clean, 2), ":"))
	default:
		return strings.Join(macPairs(clean, 2), ":")
	}
}

// MACBytes 把 12 位十六进制拆成 6 个字节。
func MACBytes(clean string) []int {
	bytes := make([]int, 6)
	// 每 2 位十六进制解析为 1 字节；前 3 字节即 OUI，用于厂商查询
	for i := 0; i < 6; i++ {
		value, _ := parseInt(clean[i*2:i*2+2], 16)
		bytes[i] = value
	}
	return bytes
}

// macPairs 把 12 位十六进制按指定长度切段：2 位一组是字节格式，4 位一组是 Cisco 点分格式。
func macPairs(clean string, size int) []string {
	pairs := make([]string, 0, len(clean)/size)
	for i := 0; i+size <= len(clean); i += size {
		pairs = append(pairs, clean[i:i+size])
	}
	return pairs
}
