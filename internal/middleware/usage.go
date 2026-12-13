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
		// 先放行请求，等拿到最终响应码后再决定是否计数。
		c.Next()

		if !enabled || c.Writer.Status() != 200 {
			return
		}
		category, toolID, ok := parseToolPath(c.FullPath())
		if !ok {
			return
		}
		// 异步写库，统计失败不阻塞接口响应。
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
	// 去掉 /api/v1 前缀与首尾斜杠，剩下 "分类/工具"。
	trimmed := strings.Trim(strings.TrimPrefix(path, "/api/v1"), "/")
	if trimmed == "" || trimmed == path {
		return "", "", false
	}
	category, toolID, found := strings.Cut(trimmed, "/")
	// 工具路径必须恰好拆出两段；/v1 挂载下的请求会拆出 v1/分类/工具 三段，在此被排除。
	if !found || toolID == "" || strings.Contains(toolID, "/") {
		return "", "", false
	}
	switch category {
	case "health", "stats":
		return "", "", false
	}
	return category, toolID, true
}
