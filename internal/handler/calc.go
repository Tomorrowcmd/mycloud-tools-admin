package handler

import (
	"github.com/gin-gonic/gin"

	"mycloud-tools-admin/internal/param"
)

// TaxCalculator 计算工资薪金个税、年终奖计税与到手收入。
func (a *API) TaxCalculator(_ *gin.Context, values param.Values) (any, error) {
	salary, err := values.RequireNumber("salary", "税前月薪")
	if err != nil {
		return nil, err
	}
	return a.Svc.CalculateTax(salary,
		values.Float("insurance", 2000),
		values.Float("special", 2000),
		values.Float("bonus", 0),
		values.Bool("bonusSeparate", true))
}

// CurrencyConverter 货币汇率换算，汇率优先取缓存的上游实时数据。
func (a *API) CurrencyConverter(c *gin.Context, values param.Values) (any, error) {
	amount, err := values.RequireNumber("amount", "金额")
	if err != nil {
		return nil, err
	}
	return a.Svc.ConvertCurrency(c.Request.Context(), amount,
		values.String("from", "USD"), values.String("to", "CNY"))
}
