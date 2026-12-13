// Package middleware 提供 gin 中间件：异常恢复、访问日志、跨域与工具调用统计。
package middleware

import (
	"log"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// Access 把每条请求打一行日志，配合 GoLand 控制台的时间戳前缀阅读：
//
//	[req] GET  200    12ms  127.0.0.1       /api/v1/network/ip-lookup?ip=8.8.8.8
//	[err] POST 400     1ms  127.0.0.1       /api/v1/calc/tax-calculator
//
// 4xx/5xx 用 [err] 前缀，方便在长日志里一眼捞出来。
func Access(enabled bool) gin.HandlerFunc {
	if !enabled {
		// 关闭日志时直接返回直通闭包，避免每次请求再做判断。
		return func(c *gin.Context) { c.Next() }
	}
	return func(c *gin.Context) {
		started := time.Now()
		c.Next()
		// 微秒换算成毫秒，日志里保留一位小数。
		cost := float64(time.Since(started).Microseconds()) / 1000

		path := c.Request.URL.Path
		if query := c.Request.URL.RawQuery; query != "" {
			path += "?" + query
		}

		tag := "[req]"
		if c.Writer.Status() >= 400 {
			tag = "[err]"
		}
		log.Printf("%s %-4s %-3d %8.1fms  %-15s %s",
			tag, c.Request.Method, c.Writer.Status(), cost, requestIP(c.Request), path)
	}
}

// requestIP 取调用方 IP：优先反向代理写入的转发头，其次连接地址。
func requestIP(request *http.Request) string {
	if forwarded := request.Header.Get("X-Forwarded-For"); forwarded != "" {
		if first, _, found := strings.Cut(forwarded, ","); found {
			return strings.TrimSpace(first)
		}
		return strings.TrimSpace(forwarded)
	}
	if real := request.Header.Get("X-Real-IP"); real != "" {
		return strings.TrimSpace(real)
	}
	host, _, err := net.SplitHostPort(request.RemoteAddr)
	if err != nil {
		return strings.TrimSpace(request.RemoteAddr)
	}
	return host
}
