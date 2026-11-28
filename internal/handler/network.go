package handler

import (
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"mycloud-tools-admin/internal/param"
	"mycloud-tools-admin/internal/service"
)

// network 分组下 11 个接口的 handler。参数名、默认值、取值范围全部对齐前端
// src/tools/network/index.ts 的 fields 声明，保证本地模式与后端模式结果一致。

// IPLookup 查询 IP 的分类、进制表示与可选归属地。
func (a *API) IPLookup(c *gin.Context, values param.Values) (any, error) {
	self := values.Bool("self", false)
	rawIP := values.String("ip", "")
	if !self {
		if _, err := values.Require("ip", "IP 地址"); err != nil {
			return nil, err
		}
	}
	return a.Svc.LookupIP(c.Request.Context(), rawIP, values.Bool("remote", true), self, service.ClientIP(c.Request))
}

// IPv6Lookup 展开/压缩 IPv6 地址并给出分组明细。
func (a *API) IPv6Lookup(_ *gin.Context, values param.Values) (any, error) {
	input, err := values.Require("input", "IPv6 地址")
	if err != nil {
		return nil, err
	}
	return a.Svc.IPv6Lookup(input, values.ClampInt("prefix", 64, 0, 128))
}

// DNSLookup 查询 DNS 记录。
func (a *API) DNSLookup(c *gin.Context, values param.Values) (any, error) {
	domain, err := values.Require("domain", "域名")
	if err != nil {
		return nil, err
	}
	return a.Svc.ResolveDNS(c.Request.Context(), domain,
		values.StringSlice("types", []string{"A", "AAAA", "MX", "TXT", "NS"}),
		values.String("provider", "google"))
}

// DomainResolve 查询域名最终 IP 与 CNAME 链。
func (a *API) DomainResolve(c *gin.Context, values param.Values) (any, error) {
	domain, err := values.Require("domain", "域名")
	if err != nil {
		return nil, err
	}
	return a.Svc.ResolveDomain(c.Request.Context(), domain, values.String("provider", "google"), values.Bool("ipv6", true))
}

// WhoisLookup 查询域名注册信息。
func (a *API) WhoisLookup(c *gin.Context, values param.Values) (any, error) {
	domain, err := values.Require("domain", "域名")
	if err != nil {
		return nil, err
	}
	return a.Svc.Whois(c.Request.Context(), domain, values.Bool("raw", false))
}

// PingTest 对目标做连通性探测（优先 ICMP，权限不足时回退 TCP）。
func (a *API) PingTest(c *gin.Context, values param.Values) (any, error) {
	target, err := values.Require("target", "目标")
	if err != nil {
		return nil, err
	}
	return a.Svc.Ping(c.Request.Context(), target,
		values.ClampInt("count", 5, 1, 20),
		values.ClampInt("interval", 500, 100, 5000),
		values.ClampInt("timeout", 3000, 500, 20000))
}

// HTTPHeaderLookup 由服务端代理请求并返回完整响应头。
func (a *API) HTTPHeaderLookup(c *gin.Context, values param.Values) (any, error) {
	rawURL, err := values.Require("url", "目标 URL")
	if err != nil {
		return nil, err
	}
	method := strings.ToUpper(values.String("method", "GET"))
	if method != "GET" && method != "HEAD" {
		method = "GET"
	}
	return a.Svc.FetchHeaders(c.Request.Context(), rawURL, method, values.String("headers", "Accept: application/json"))
}

// UserAgentParse 解析 UA 字符串；useCurrent 为真时取本次请求的 UA。
func (a *API) UserAgentParse(c *gin.Context, values param.Values) (any, error) {
	ua := strings.TrimSpace(values.String("ua", ""))
	if values.Bool("useCurrent", true) || ua == "" {
		ua = c.Request.UserAgent()
	}
	if ua == "" {
		ua = values.String("ua", "")
	}
	return a.Svc.ParseUserAgent(ua), nil
}

// MACAddressLookup 查询/转换或随机生成 MAC 地址。
func (a *API) MACAddressLookup(_ *gin.Context, values param.Values) (any, error) {
	style := values.String("style", "colon")
	if values.String("mode", "lookup") == "generate" {
		return a.Svc.MACGenerate(style, values.ClampInt("count", 5, 1, 50),
			values.Bool("locallyAdministered", false), values.Bool("multicast", false))
	}
	input, err := values.Require("input", "MAC 地址")
	if err != nil {
		return nil, err
	}
	return a.Svc.MACLookup(input, style)
}

// PortLookup 查询端口用途。
func (a *API) PortLookup(_ *gin.Context, values param.Values) (any, error) {
	rows, matched, total, err := a.Svc.Store.SearchPorts(
		strings.TrimSpace(strings.ToLower(values.String("keyword", ""))),
		values.String("range", "all"),
	)
	if err != nil {
		return nil, err
	}
	return gin.H{
		"table": rows,
		"stats": portStats(matched, total),
	}, nil
}

// portStats 生成端口查询的统计说明，与前端 stats 文案风格保持一致。
func portStats(matched, total int) string {
	return "端口库共 " + strconv.Itoa(total) + " 条，本次匹配 " + strconv.Itoa(matched) + " 条"
}

// SSLCertCheck 读取站点证书链与 TLS 详细信息。
func (a *API) SSLCertCheck(c *gin.Context, values param.Values) (any, error) {
	rawURL, err := values.Require("url", "站点地址")
	if err != nil {
		return nil, err
	}
	timeout := time.Duration(values.ClampInt("timeout", 5000, 1000, 20000)) * time.Millisecond
	return a.Svc.CheckSSL(c.Request.Context(), rawURL, timeout)
}
