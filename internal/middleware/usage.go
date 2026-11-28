package middleware

import (
	"log"
	"strings"

	"github.com/gin-gonic/gin"

	"mycloud-tools-admin/internal/store"
)

// Usage 记录工具调用次数与最近使用时间，供首页/设置页展示使用热度。
// 只统计返回 code = 0 的成功请求，避免参数错误也被计入热度。
func Usage(st *store.Store, enabled bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if !enabled || c.Writer.Status() != 200 {
			return
		}
		category, toolID, ok := parseToolPath(c.FullPath())
		if !ok {
			return
		}
		go func() {
			if err := st.BumpUsage(toolID, category); err != nil {
				log.Printf("[usage] 记录 %s 失败：%v", toolID, err)
			}
		}()
	}
}

// parseToolPath 从 /api/v1/{category}/{tool} 中拆出分类与工具 id。
// health、stats 这类非工具接口不计入统计。
func parseToolPath(path string) (category, toolID string, ok bool) {
	trimmed := strings.Trim(strings.TrimPrefix(path, "/api/v1"), "/")
	if trimmed == "" || trimmed == path {
		return "", "", false
	}
	category, toolID, found := strings.Cut(trimmed, "/")
	if !found || toolID == "" || strings.Contains(toolID, "/") {
		return "", "", false
	}
	switch category {
	case "health", "stats":
		return "", "", false
	}
	return category, toolID, true
}
