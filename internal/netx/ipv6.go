package netx

import (
	"strconv"
	"strings"

	"mycloud-tools-admin/internal/resp"
)

// ExpandIPv6 把任意合法写法的 IPv6 展开成 8 组 4 位小写十六进制，
// 支持 :: 压缩、[] 包裹与 ::ffff:1.2.3.4 这类 IPv4 兼容写法。
func ExpandIPv6(input string) (string, error) {
	text := strings.TrimSpace(input)
	if strings.HasPrefix(text, "[") && strings.HasSuffix(text, "]") {
		text = text[1 : len(text)-1]
	}
	if zone := strings.IndexByte(text, '%'); zone >= 0 {
		text = text[:zone]
	}

	// 末尾的 IPv4 兼容写法先折算成两个十六进制分组
	if idx := lastIPv4Suffix(text); idx >= 0 {
		v4Text := text[idx+1:]
		v4, err := AnalyzeIPv4(v4Text)
		if err != nil {
			return "", resp.BadParam("非法的 IPv6 地址：%s", input)
		}
		hi := v4.Parts[0]<<8 | v4.Parts[1]
		lo := v4.Parts[2]<<8 | v4.Parts[3]
		text = text[:idx] + strconv.FormatInt(int64(hi), 16) + ":" + strconv.FormatInt(int64(lo), 16)
	}

	if text == "" || !isHexColon(text) {
		return "", resp.BadParam("非法的 IPv6 地址：%s", input)
	}
	if strings.Count(text, "::") > 1 {
		return "", resp.BadParam("IPv6 中 :: 只能出现一次")
	}

	var groups []string
	if strings.Contains(text, "::") {
		left, right, _ := strings.Cut(text, "::")
		var leftParts, rightParts []string
		if left != "" {
			leftParts = strings.Split(left, ":")
		}
		if right != "" {
			rightParts = strings.Split(right, ":")
		}
		missing := 8 - len(leftParts) - len(rightParts)
		if missing < 0 {
			return "", resp.BadParam("IPv6 组数超过 8 组")
		}
		groups = append(groups, leftParts...)
		for i := 0; i < missing; i++ {
			groups = append(groups, "0")
		}
		groups = append(groups, rightParts...)
	} else {
		groups = strings.Split(text, ":")
		if len(groups) != 8 {
			return "", resp.BadParam("IPv6 应为 8 组，当前 %d 组", len(groups))
		}
	}

	normalized := make([]string, 0, len(groups))
	for _, group := range groups {
		if group == "" || len(group) > 4 || !isHex(group) {
			return "", resp.BadParam("非法的 IPv6 分组：%s", group)
		}
		normalized = append(normalized, padStart(strings.ToLower(group), 4, '0'))
	}
	return strings.Join(normalized, ":"), nil
}

// CompressIPv6 找出最长的连续全零分组用 :: 压缩，长度不足 2 时不压缩。
func CompressIPv6(full string) string {
	groups := strings.Split(full, ":")
	bestStart, bestLength := -1, 0
	currentStart, currentLength := -1, 0
	for index, group := range groups {
		if group == "0000" {
			if currentStart == -1 {
				currentStart = index
			}
			currentLength++
			if currentLength > bestLength {
				bestStart, bestLength = currentStart, currentLength
			}
			continue
		}
		currentStart, currentLength = -1, 0
	}

	trimmed := make([]string, len(groups))
	for i, group := range groups {
		trimmed[i] = strings.TrimLeft(group, "0")
		if trimmed[i] == "" {
			trimmed[i] = "0"
		}
	}
	if bestLength < 2 {
		return strings.Join(trimmed, ":")
	}
	left := strings.Join(trimmed[:bestStart], ":")
	right := strings.Join(trimmed[bestStart+bestLength:], ":")
	result := left + "::" + right
	result = strings.Replace(result, ":::", "::", 1)
	if strings.HasSuffix(result, ":::") {
		result = strings.TrimSuffix(result, ":::") + "::"
	}
	return result
}

// IPv6Type 按前缀判断地址类型。
func IPv6Type(full string) string {
	switch {
	case full == "0000:0000:0000:0000:0000:0000:0000:0000":
		return "未指定地址（::）"
	case full == "0000:0000:0000:0000:0000:0000:0000:0001":
		return "回环地址（::1）"
	case strings.HasPrefix(full, "fe80"):
		return "链路本地地址（fe80::/10）"
	case strings.HasPrefix(full, "fc"), strings.HasPrefix(full, "fd"):
		return "唯一本地地址（fc00::/7）"
	case strings.HasPrefix(full, "ff"):
		return "组播地址（ff00::/8）"
	case strings.HasPrefix(full, "0000:0000:0000:0000:0000:ffff"):
		return "IPv4 映射地址（::ffff:0:0/96）"
	case strings.HasPrefix(full, "2001:0db8"):
		return "文档示例地址（2001:db8::/32）"
	case strings.HasPrefix(full, "2"):
		return "全球单播地址（2000::/3）"
	default:
		return "其他 / 保留地址"
	}
}

// IPv6ReversePtr 生成 ip6.arpa 反向解析域名。
func IPv6ReversePtr(full string) string {
	hex := strings.ReplaceAll(full, ":", "")
	runes := []rune(hex)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes) + ".ip6.arpa"
}

// lastIPv4Suffix 返回形如 ":1.2.3.4" 结尾中冒号的位置，不存在时返回 -1。
func lastIPv4Suffix(text string) int {
	colon := strings.LastIndexByte(text, ':')
	if colon < 0 || colon == len(text)-1 {
		return -1
	}
	tail := text[colon+1:]
	parts := strings.Split(tail, ".")
	if len(parts) != 4 {
		return -1
	}
	for _, part := range parts {
		if part == "" || len(part) > 3 || !allDigits(part) {
			return -1
		}
	}
	return colon
}

func isHexColon(text string) bool {
	for _, r := range text {
		if r != ':' && !(r >= '0' && r <= '9') && !(r >= 'a' && r <= 'f') && !(r >= 'A' && r <= 'F') {
			return false
		}
	}
	return true
}

func isHex(text string) bool {
	for _, r := range text {
		if !(r >= '0' && r <= '9') && !(r >= 'a' && r <= 'f') && !(r >= 'A' && r <= 'F') {
			return false
		}
	}
	return true
}
