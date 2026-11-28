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

var schemePattern = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9+.\-]*://`)

// ParseDomain 去掉协议、路径与端口，只保留主机名。
func ParseDomain(input string) (*DomainInfo, error) {
	text := strings.TrimSpace(input)
	text = schemePattern.ReplaceAllString(text, "")
	if slash := strings.IndexByte(text, '/'); slash >= 0 {
		text = text[:slash]
	}
	if at := strings.LastIndexByte(text, '@'); at >= 0 {
		text = text[at+1:]
	}
	text = strings.TrimSuffix(text, ".")
	if colon := strings.LastIndexByte(text, ':'); colon >= 0 && !strings.Contains(text[colon+1:], ":") {
		if _, err := strconv.Atoi(text[colon+1:]); err == nil {
			text = text[:colon]
		}
	}
	if text == "" {
		return nil, resp.MissingParam("域名")
	}

	isIP := isDottedQuad(text) || strings.Contains(text, ":")
	parts := strings.Split(text, ".")
	tld := parts[len(parts)-1]
	registrable := text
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

func parseInt(text string, base int) (int, error) {
	value, err := strconv.ParseInt(text, base, 64)
	return int(value), err
}
