package netx

import (
	"regexp"
	"strconv"
	"strings"

	"mycloud-tools-admin/internal/resp"
)

// DomainInfo 是从任意输入中提取的域名信息。
type DomainInfo struct {
	Domain      string
	Host        string
	Registrable string
	TLD         string
	IsIP        bool
}

// schemePattern 匹配 https:// 等协议前缀，提取域名前先剥掉
var schemePattern = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9+.\-]*://`)

// ParseDomain 去掉协议、路径与端口，只保留主机名。
func ParseDomain(input string) (*DomainInfo, error) {
	text := strings.TrimSpace(input)
	text = schemePattern.ReplaceAllString(text, "")
	if slash := strings.IndexByte(text, '/'); slash >= 0 {
		text = text[:slash]
	}
	// 剥掉 user:pass@ 形式的用户信息
	if at := strings.LastIndexByte(text, '@'); at >= 0 {
		text = text[at+1:]
	}
	// 末尾的点是 FQDN 根标签，展示无意义，去掉
	text = strings.TrimSuffix(text, ".")
	// 仅当最后一个冒号后是纯数字（端口）时才剥掉；含多个冒号说明是 IPv6，不能误删
	if colon := strings.LastIndexByte(text, ':'); colon >= 0 && !strings.Contains(text[colon+1:], ":") {
		if _, err := strconv.Atoi(text[colon+1:]); err == nil {
			text = text[:colon]
		}
	}
	if text == "" {
		return nil, resp.MissingParam("域名")
	}

	// IPv4 形如四段点分数字，IPv6 含冒号；IP 输入没有 TLD 语义
	isIP := isDottedQuad(text) || strings.Contains(text, ":")
	parts := strings.Split(text, ".")
	tld := parts[len(parts)-1]
	registrable := text
	// 可注册域名近似取最后两段标签（不处理 co.uk 这类多级后缀）
	if len(parts) >= 2 {
		registrable = strings.Join(parts[len(parts)-2:], ".")
	}
	if isIP {
		tld = ""
	} else {
		tld = strings.ToUpper(tld)
	}
	return &DomainInfo{Domain: text, Host: text, Registrable: registrable, TLD: tld, IsIP: isIP}, nil
}

// isDottedQuad 判断是否为点分十进制 IPv4 形态（只做形状判断，不替代严格校验）。
func isDottedQuad(text string) bool {
	parts := strings.Split(text, ".")
	if len(parts) != 4 {
		return false
	}
	for _, part := range parts {
		if part == "" || len(part) > 3 || !allDigits(part) {
			return false
		}
		value, _ := strconv.Atoi(part)
		if value > 255 {
			return false
		}
	}
	return true
}

// parseInt 按指定进制解析整数，供 MAC / IPv6 分组的十六进制转换使用。
func parseInt(text string, base int) (int, error) {
	value, err := strconv.ParseInt(text, base, 64)
	return int(value), err
}
