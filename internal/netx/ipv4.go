package netx

import (
	"fmt"
	"strconv"
	"strings"

	"mycloud-tools-admin/internal/resp"
)

// IPv4Info 是一次 IPv4 分析的全部结果，字段与前端 network/lib.ts 的 Ipv4Info 对应。
type IPv4Info struct {
	Parts       []int
	Text        string
	Int         uint32
	Hex         string
	Binary      string
	Octal       string
	ClassName   string
	IsPrivate   bool
	IsLoopback  bool
	IsMulticast bool
	IsLinkLocal bool
	IsReserved  bool
	IsBroadcast bool
	Scope       string
}

// ParseIPv4 校验并拆分点分十进制 IPv4，非法时返回面向用户的中文错误。
func ParseIPv4(input string) ([]int, error) {
	parts := strings.Split(strings.TrimSpace(input), ".")
	if len(parts) != 4 {
		return nil, resp.BadParam("IPv4 应为 4 段，当前 %d 段", len(parts))
	}
	numbers := make([]int, 0, 4)
	for _, part := range parts {
		if part == "" || len(part) > 3 || !allDigits(part) {
			return nil, resp.BadParam("非法的 IPv4 段：%s", part)
		}
		value, err := strconv.Atoi(part)
		if err != nil || value > 255 {
			return nil, resp.BadParam("IPv4 段超出 0-255：%s", part)
		}
		numbers = append(numbers, value)
	}
	return numbers, nil
}

func IPv4ToInt(parts []int) uint32 {
	var value uint32
	for _, part := range parts {
		value = value*256 + uint32(part)
	}
	return value
}

func IntToIPv4(value uint32) string {
	return fmt.Sprintf("%d.%d.%d.%d", (value>>24)&0xff, (value>>16)&0xff, (value>>8)&0xff, value&0xff)
}

// AnalyzeIPv4 输出类别、作用域与各种进制表示。
func AnalyzeIPv4(input string) (*IPv4Info, error) {
	parts, err := ParseIPv4(input)
	if err != nil {
		return nil, err
	}
	value := IPv4ToInt(parts)
	first := parts[0]

	className := "E 类（保留）"
	switch {
	case first < 128:
		className = "A 类"
	case first < 192:
		className = "B 类"
	case first < 224:
		className = "C 类"
	case first < 240:
		className = "D 类（组播）"
	}

	isPrivate := first == 10 ||
		(first == 172 && parts[1] >= 16 && parts[1] <= 31) ||
		(first == 192 && parts[1] == 168)
	isLoopback := first == 127
	isMulticast := first >= 224 && first < 240
	isLinkLocal := first == 169 && parts[1] == 254
	isReserved := first >= 240 || value == 0
	isBroadcast := value == 0xffffffff

	scope := "公网地址"
	switch {
	case isBroadcast:
		scope = "受限广播地址"
	case isLoopback:
		scope = "本机回环"
	case isMulticast:
		scope = "组播地址"
	case isLinkLocal:
		scope = "链路本地（DHCP 失败自动分配）"
	case isReserved:
		scope = "保留地址"
	case isPrivate:
		scope = "私有地址（内网）"
	}

	binary := make([]string, 4)
	octal := make([]string, 4)
	for i, part := range parts {
		binary[i] = padStart(strconv.FormatInt(int64(part), 2), 8, '0')
		octal[i] = padStart(strconv.FormatInt(int64(part), 8), 3, '0')
	}

	return &IPv4Info{
		Parts:       parts,
		Text:        strings.Join(strParts(parts), "."),
		Int:         value,
		Hex:         "0x" + strings.ToUpper(padStart(strconv.FormatUint(uint64(value), 16), 8, '0')),
		Binary:      strings.Join(binary, "."),
		Octal:       strings.Join(octal, "."),
		ClassName:   className,
		IsPrivate:   isPrivate,
		IsLoopback:  isLoopback,
		IsMulticast: isMulticast,
		IsLinkLocal: isLinkLocal,
		IsReserved:  isReserved,
		IsBroadcast: isBroadcast,
		Scope:       scope,
	}, nil
}

// IPv4ReversePtr 生成 in-addr.arpa 反向解析域名，例如 1.2.3.4 → 4.3.2.1.in-addr.arpa。
func IPv4ReversePtr(parts []int) string {
	reversed := make([]string, len(parts))
	for i, part := range parts {
		reversed[len(parts)-1-i] = strconv.Itoa(part)
	}
	return strings.Join(reversed, ".") + ".in-addr.arpa"
}

// SubnetInfo 是 CIDR 子网分析结果。
type SubnetInfo struct {
	CIDR           string
	Network        string
	Broadcast      string
	Mask           string
	MaskBinary     string
	Wildcard       string
	FirstHost      string
	LastHost       string
	TotalAddresses uint64
	UsableHosts    uint64
	Prefix         int
	ClassName      string
	Scope          string
}

// AnalyzeSubnet 计算网络地址、广播地址、可用主机范围；prefix >= 31 时按点对点链路处理。
func AnalyzeSubnet(input string) (*SubnetInfo, error) {
	fields := strings.Split(strings.TrimSpace(input), "/")
	info, err := AnalyzeIPv4(fields[0])
	if err != nil {
		return nil, err
	}
	prefix := 24
	if len(fields) > 1 && strings.TrimSpace(fields[1]) != "" {
		parsed, convErr := strconv.Atoi(strings.TrimSpace(fields[1]))
		if convErr != nil {
			return nil, resp.BadParam("CIDR 前缀应在 0-32 之间")
		}
		prefix = parsed
	}
	if prefix < 0 || prefix > 32 {
		return nil, resp.BadParam("CIDR 前缀应在 0-32 之间")
	}

	var mask uint32
	if prefix > 0 {
		mask = 0xffffffff << (32 - prefix)
	}
	network := info.Int & mask
	broadcast := network | ^mask
	total := uint64(1) << (32 - prefix)
	usable := total - 2
	if prefix >= 31 {
		usable = total
	}

	firstHost := IntToIPv4(network + 1)
	lastHost := IntToIPv4(broadcast - 1)
	if prefix >= 31 {
		firstHost = IntToIPv4(network)
		lastHost = IntToIPv4(broadcast)
	}

	maskBinary := padStart(strconv.FormatUint(uint64(mask), 2), 32, '0')
	grouped := make([]string, 0, 4)
	for i := 0; i < 32; i += 8 {
		grouped = append(grouped, maskBinary[i:i+8])
	}
	networkInfo, _ := AnalyzeIPv4(IntToIPv4(network))

	return &SubnetInfo{
		CIDR:           fmt.Sprintf("%s/%d", IntToIPv4(network), prefix),
		Network:        IntToIPv4(network),
		Broadcast:      IntToIPv4(broadcast),
		Mask:           IntToIPv4(mask),
		MaskBinary:     strings.Join(grouped, "."),
		Wildcard:       IntToIPv4(^mask),
		FirstHost:      firstHost,
		LastHost:       lastHost,
		TotalAddresses: total,
		UsableHosts:    usable,
		Prefix:         prefix,
		ClassName:      info.ClassName,
		Scope:          networkInfo.Scope,
	}, nil
}

func allDigits(text string) bool {
	for _, r := range text {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func strParts(parts []int) []string {
	out := make([]string, len(parts))
	for i, part := range parts {
		out[i] = strconv.Itoa(part)
	}
	return out
}

func padStart(text string, length int, pad rune) string {
	if len(text) >= length {
		return text
	}
	return strings.Repeat(string(pad), length-len(text)) + text
}
