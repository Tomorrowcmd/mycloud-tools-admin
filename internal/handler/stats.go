package handler

import (
	"github.com/gin-gonic/gin"

	"mycloud-tools-admin/internal/param"
	"mycloud-tools-admin/internal/resp"
)

// UsageStats 返回工具调用热度，供首页/设置页展示；非前端工具接口，仅供运维查看。
func (a *API) UsageStats(_ *gin.Context, values param.Values) (any, error) {
	// 条数收敛到 1-500，避免一次性拉取过多统计行
	limit := values.ClampInt("limit", 50, 1, 500)
	rows, err := a.Svc.Store.Usage(limit)
	if err != nil {
		return nil, resp.Internal(err)
	}
	// data key 为 table / total，与前端 results 声明一致
	return gin.H{"table": rows, "total": len(rows)}, nil
}
