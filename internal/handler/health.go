package handler

import (
	"fmt"
	"runtime"
	"time"

	"github.com/gin-gonic/gin"

	"mycloud-tools-admin/internal/param"
	"mycloud-tools-admin/internal/resp"
)

// Version 由构建时 -ldflags 注入，未注入时为 dev。
var Version = "dev"

// startedAt 记录进程启动时刻，用于计算健康检查页展示的持续运行时长。
var startedAt = time.Now()

// Health 供前端设置页的「测试后端连接」使用，必须返回 status = "ok"。
func (a *API) Health(c *gin.Context, _ param.Values) (any, error) {
	now := a.Svc.Now()

	// data 的顶层 key 与前端设置页约定一致，勿随意改名
	return gin.H{
		"status":    "ok",
		"service":   "mycloud-tools-admin",
		"version":   Version,
		"time":      now.Format("2006-01-02 15:04:05"),
		"iso":       now.Format("2006-01-02T15:04:05-07:00"),
		"timestamp": now.UnixMilli(),
		"timezone":  a.Cfg.Timezone.String(),
		"uptime":    formatUptime(time.Since(startedAt)),
		"go":        runtime.Version(),
		"listen":    a.Cfg.Addr,
		"db":        a.databaseStatus(),
	}, nil
}

// databaseStatus 组装数据库自检信息；查询失败只标记 db.ok = false，不影响整体健康响应。
func (a *API) databaseStatus() gin.H {
	counts, err := a.Svc.Store.TableCounts()
	status := gin.H{
		"driver": "postgresql",
		"target": a.Svc.Store.Target(),
	}
	if err != nil {
		status["ok"] = false
		status["error"] = err.Error()
		return status
	}
	status["ok"] = true
	status["tables"] = counts
	return status
}

// formatUptime 按时长量级选择单位，格式化成「X 天 Y 小时 Z 分」的中文表达。
func formatUptime(elapsed time.Duration) string {
	seconds := int64(elapsed.Seconds())
	days := seconds / 86400
	hours := seconds % 86400 / 3600
	minutes := seconds % 3600 / 60
	if days > 0 {
		return fmt.Sprintf("%d 天 %d 小时 %d 分", days, hours, minutes)
	}
	if hours > 0 {
		return fmt.Sprintf("%d 小时 %d 分", hours, minutes)
	}
	return fmt.Sprintf("%d 分 %d 秒", minutes, seconds%60)
}

// NotFound 处理未注册的路径，保持统一信封格式。
func NotFound(c *gin.Context) {
	// 非业务错误也走统一信封，前端解析响应结构时不需要分支处理
	c.JSON(404, resp.Envelope{
		Code:    resp.CodeBadParam,
		Message: fmt.Sprintf("接口不存在：%s %s", c.Request.Method, c.Request.URL.Path),
		Data:    gin.H{},
	})
}

// MethodNotAllowed 处理方法不匹配的情况。
func MethodNotAllowed(c *gin.Context) {
	c.JSON(405, resp.Envelope{
		Code:    resp.CodeBadParam,
		Message: fmt.Sprintf("该接口不支持 %s 方法", c.Request.Method),
		Data:    gin.H{},
	})
}
