package handler

import (
	"github.com/gin-gonic/gin"

	"mycloud-tools-admin/internal/param"
)

// CurrentTimestamp 返回服务器当前时间的多种表示，可附带与客户端时钟的偏差。
func (a *API) CurrentTimestamp(_ *gin.Context, values param.Values) (any, error) {
	// clientMs 是客户端当前毫秒时间戳，服务端据此计算并返回两端时钟偏差
	return a.Svc.CurrentTimestamp(int64(values.Float("clientMs", 0))), nil
}

// HolidayLookup 查询某年的法定节假日与调休安排。
func (a *API) HolidayLookup(_ *gin.Context, values param.Values) (any, error) {
	// 未传年份时默认服务器当前年份（按配置时区计算），与前端默认行为一致
	year := values.Int("year", a.Svc.Now().Year())
	return a.Svc.Holidays(year, values.String("keyword", ""), values.Bool("onlyStatutory", false))
}
