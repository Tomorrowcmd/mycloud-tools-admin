package handler

import (
	"strings"

	"github.com/gin-gonic/gin"

	"mycloud-tools-admin/internal/param"
	"mycloud-tools-admin/internal/resp"
)

// HTTPStatusLookup 查询 HTTP 状态码，keyword 为空时返回全部。
func (a *API) HTTPStatusLookup(_ *gin.Context, values param.Values) (any, error) {
	// 关键词先转小写，与 SQL 侧 LOWER() 匹配规则保持一致
	keyword := strings.TrimSpace(strings.ToLower(values.String("keyword", "")))
	rows, err := a.Svc.Store.SearchHTTPStatus(keyword)
	if err != nil {
		// 数据库错误统一转 50001 内部错误，不向前端暴露原始错误细节
		return nil, resp.Internal(err)
	}
	// data key 为 table，与前端 results 声明一致
	return gin.H{"table": rows}, nil
}

// MIMELookup 查询扩展名与 MIME 类型的双向映射。
func (a *API) MIMELookup(_ *gin.Context, values param.Values) (any, error) {
	// 关键词先转小写，与 SQL 侧 LOWER() 匹配规则保持一致
	keyword := strings.TrimSpace(strings.ToLower(values.String("keyword", "")))
	rows, err := a.Svc.Store.SearchMIME(keyword)
	if err != nil {
		// 数据库错误统一转 50001 内部错误，不向前端暴露原始错误细节
		return nil, resp.Internal(err)
	}
	// data key 为 table，与前端 results 声明一致
	return gin.H{"table": rows}, nil
}
