package handler

import (
	"github.com/gin-gonic/gin"

	"mycloud-tools-admin/internal/param"
)

// CurrentTimestamp 返回服务器当前时间的多种表示，可附带与客户端时钟的偏差。
func (a *API) CurrentTimestamp(_ *gin.Context, values param.Values) (any, error) {
	return a.Svc.CurrentTimestamp(int64(values.Float("clientMs", 0))), nil
}

// HolidayLookup 查询某年的法定节假日与调休安排。
func (a *API) HolidayLookup(_ *gin.Context, values param.Values) (any, error) {
	year := values.Int("year", a.Svc.Now().Year())
	return a.Svc.Holidays(year, values.String("keyword", ""), values.Bool("onlyStatutory", false))
}
