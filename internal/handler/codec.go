package handler

import (
	"strings"

	"github.com/gin-gonic/gin"

	"mycloud-tools-admin/internal/param"
	"mycloud-tools-admin/internal/resp"
)

// HTTPStatusLookup 查询 HTTP 状态码，keyword 为空时返回全部。
func (a *API) HTTPStatusLookup(_ *gin.Context, values param.Values) (any, error) {
	keyword := strings.TrimSpace(strings.ToLower(values.String("keyword", "")))
	rows, err := a.Svc.Store.SearchHTTPStatus(keyword)
	if err != nil {
		return nil, resp.Internal(err)
	}
	return gin.H{"table": rows}, nil
}

// MIMELookup 查询扩展名与 MIME 类型的双向映射。
func (a *API) MIMELookup(_ *gin.Context, values param.Values) (any, error) {
	keyword := strings.TrimSpace(strings.ToLower(values.String("keyword", "")))
	rows, err := a.Svc.Store.SearchMIME(keyword)
	if err != nil {
		return nil, resp.Internal(err)
	}
	return gin.H{"table": rows}, nil
}
