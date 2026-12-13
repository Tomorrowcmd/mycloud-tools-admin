package middleware

import (
	"log"
	"net/http"
	"runtime/debug"

	"github.com/gin-gonic/gin"

	"mycloud-tools-admin/internal/resp"
)

// Recovery 把 panic 转成 50001 响应，避免连接被直接掐断让前端只看到网络错误。
func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if recovered := recover(); recovered != nil {
				// 完整堆栈写入日志便于排查；响应体只返回统一信封，不向前端暴露内部细节。
				log.Printf("[panic] %s %s: %v\n%s", c.Request.Method, c.Request.URL.Path, recovered, debug.Stack())
				c.AbortWithStatusJSON(http.StatusInternalServerError, resp.Envelope{
					Code:    resp.CodeInternal,
					Message: "服务器内部错误，请查看服务端日志",
					Data:    gin.H{},
				})
			}
		}()
		c.Next()
	}
}
