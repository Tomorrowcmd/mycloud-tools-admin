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
	// [::1] 是 URL 场景的方括号写法，先剥掉方括号再解析
	if strings.HasPrefix(text, "[") && strings.HasSuffix(text, "]") {
		text = text[1 : len(text)-1]
	}
	// %eth0 是区域（zone）标识，只在本机有意义，解析时去掉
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
		// IPv4 的 4 个字节折算成 2 个十六进制分组：前两字节为高位组，后两字节为低位组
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
		// :: 代表中间省略的若干全零分组，按 8 组总数补回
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
		// 统一小写并补零到 4 位，得到规范的全称形式，供压缩、类型判断与反向解析复用
		normalized = append(normalized, padStart(strings.ToLower(group), 4, '0'))
	}
	return strings.Join(normalized, ":"), nil
}

// CompressIPv6 找出最长的连续全零分组用 :: 压缩，长度不足 2 时不压缩。
func CompressIPv6(full string) string {
	groups := strings.Split(full, ":")
	// 记录最长的连续全零分组段；RFC 5952 规定只压缩最长的一段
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
	// 只有 1 组全零时压缩没有收益，不写 ::（RFC 5952 建议）
	if bestLength < 2 {
		return strings.Join(trimmed, ":")
	}
	left := strings.Join(trimmed[:bestStart], ":")
	right := strings.Join(trimmed[bestStart+bestLength:], ":")
	result := left + "::" + right
	// 压缩段位于开头或结尾时会与空侧拼出 ":::"，统一归一成 "::"
	result = strings.Replace(result, ":::", "::", 1)
	if strings.HasSuffix(result, ":::") {
		result = strings.TrimSuffix(result, ":::") + "::"
	}
	return result
}

// IPv6Type 按前缀判断地址类型。
func IPv6Type(full string) string {
	// full 已是展开后的小写 4 位形式，直接按字符串前缀匹配即可判断类型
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
	// 去掉冒号得到 32 个十六进制数字，逐字符逆序后追加 .ip6.arpa 后缀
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

// isHexColon 判断是否只含十六进制数字与冒号，作为 IPv6 的快速字符集校验。
func isHexColon(text string) bool {
	for _, r := range text {
		if r != ':' && !(r >= '0' && r <= '9') && !(r >= 'a' && r <= 'f') && !(r >= 'A' && r <= 'F') {
			return false
		}
	}
	return true
}

// isHex 判断单个 IPv6 分组是否为合法的十六进制数。
func isHex(text string) bool {
	for _, r := range text {
		if !(r >= '0' && r <= '9') && !(r >= 'a' && r <= 'f') && !(r >= 'A' && r <= 'F') {
			return false
		}
	}
	return true
}
