package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// CORS 放开跨域。开发环境前端走 vite 代理属于同源请求，这里主要服务于
// 前端直连 9020 端口或部署到不同域名的场景。
func CORS(allowOrigins []string) gin.HandlerFunc {
	// 白名单为空或包含 "*" 时视为放开全部来源。
	allowAll := len(allowOrigins) == 0
	for _, origin := range allowOrigins {
		if origin == "*" {
			allowAll = true
			break
		}
	}

	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if origin != "" {
			if allowAll {
				// 带凭证时不能用 *，回显请求来源
				c.Header("Access-Control-Allow-Origin", origin)
				c.Header("Vary", "Origin")
			} else if containsOrigin(allowOrigins, origin) {
				c.Header("Access-Control-Allow-Origin", origin)
				c.Header("Vary", "Origin")
			}
			c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			c.Header("Access-Control-Allow-Headers", "Content-Type, X-Client, X-Request-Id")
			c.Header("Access-Control-Max-Age", "600")
		}
		// 预检请求到此为止，直接返回 204，不进入业务 handler。
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

// containsOrigin 忽略大小写判断来源是否在白名单内。
func containsOrigin(origins []string, origin string) bool {
	for _, item := range origins {
		if strings.EqualFold(item, origin) {
			return true
		}
	}
	return false
}
