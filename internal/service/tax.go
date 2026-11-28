package service

import (
	"fmt"
	"math"

	"mycloud-tools-admin/internal/num"
	"mycloud-tools-admin/internal/resp"
	"mycloud-tools-admin/internal/store"
)

// taxThreshold 综合所得月度起征点，2019 年起为 5000 元。
const taxThreshold = 5000.0

// CalculateTax 计算工资薪金个税、年终奖计税与到手收入，税率表来自 SQLite，便于政策调整。
func (s *Services) CalculateTax(salary, insurance, special, bonus float64, separate bool) (map[string]any, error) {
	if salary < 0 {
		return nil, resp.OutOfRange("月薪不能为负数，当前 %.2f", salary)
	}
	insurance = math.Max(0, insurance)
	special = math.Max(0, special)
	bonus = math.Max(0, bonus)

	monthlyBrackets, err := s.Store.TaxBrackets("monthly")
	if err != nil {
		return nil, resp.Internal(err)
	}
	annualBrackets, err := s.Store.TaxBrackets("annual")
	if err != nil {
		return nil, resp.Internal(err)
	}
	if len(monthlyBrackets) == 0 || len(annualBrackets) == 0 {
		return nil, resp.Internal(fmt.Errorf("税率表数据缺失，请检查 tax_bracket 表"))
	}

	monthlyTaxable := math.Max(0, salary-taxThreshold-insurance-special)
	monthly := bracketTax(monthlyTaxable, monthlyBrackets)
	annualTaxable := monthlyTaxable * 12
	annual := bracketTax(annualTaxable, annualBrackets)
	netMonthly := salary - insurance - monthly.tax

	bonusInfo := resp.NewKV()
	bonusTax := 0.0
	totalNet := netMonthly * 12

	switch {
	case bonus > 0 && separate:
		monthlyBonus := bonus / 12
		bracket := bracketTax(monthlyBonus, monthlyBrackets)
		bonusTax = math.Max(0, bonus*bracket.rate-bracket.deduction)
		bonusInfo.Set("计税方式", "单独计税")
		bonusInfo.Set("查找税率基数", fmt.Sprintf("%s 元（年终奖 ÷ 12）", num.Format(monthlyBonus, 2)))
		bonusInfo.Set("适用税率", percent(bracket.rate, 2))
		bonusInfo.Set("速算扣除数", num.Format(bracket.deduction, 2)+" 元")
		bonusInfo.Set("应纳税额", num.Format(bonusTax, 2)+" 元")
		bonusInfo.Set("税后年终奖", num.Format(bonus-bonusTax, 2)+" 元")
		totalNet += bonus - bonusTax
	case bonus > 0:
		mergedTaxable := math.Max(0, (salary-taxThreshold-insurance-special)*12+bonus)
		merged := bracketTax(mergedTaxable, annualBrackets)
		bonusTax = math.Max(0, merged.tax-annual.tax)
		bonusInfo.Set("计税方式", "并入综合所得")
		bonusInfo.Set("合并后年应纳税所得额", num.Format(mergedTaxable, 2)+" 元")
		bonusInfo.Set("合并后年度税额", num.Format(merged.tax, 2)+" 元")
		bonusInfo.Set("年终奖分摊税额", num.Format(bonusTax, 2)+" 元")
		bonusInfo.Set("税后年终奖", num.Format(bonus-bonusTax, 2)+" 元")
		totalNet = (salary-insurance)*12 + bonus - merged.tax
	default:
		bonusInfo.Set("提示", "未填写年终奖")
	}

	rows := make([]map[string]any, 0, len(annualBrackets))
	for index, item := range annualBrackets {
		var monthlyDeduction float64
		if index < len(monthlyBrackets) {
			monthlyDeduction = monthlyBrackets[index].Deduction
		}
		rows = append(rows, map[string]any{
			"range":     bracketRange(item.Min, item.Max),
			"monthly":   bracketRange(item.Min/12, maxPtr(item.Max, 12)),
			"rate":      percent(item.Rate, 0),
			"deduction": fmt.Sprintf("%s（年度）/ %s（月度）", num.Format(item.Deduction, 0), num.Format(monthlyDeduction, 0)),
		})
	}

	summary := resp.NewKV()
	summary.Set("税前月薪", num.Format(salary, 2)+" 元")
	summary.Set("五险一金", num.Format(insurance, 2)+" 元")
	summary.Set("起征点", num.Format(taxThreshold, 2)+" 元")
	summary.Set("专项附加扣除", num.Format(special, 2)+" 元")
	summary.Set("月应纳税所得额", num.Format(monthlyTaxable, 2)+" 元")
	summary.Set("月适用税率", percent(monthly.rate, 2))
	summary.Set("月速算扣除数", num.Format(monthly.deduction, 2)+" 元")
	summary.Set("月应缴个税", num.Format(monthly.tax, 2)+" 元")
	summary.Set("月到手工资", num.Format(netMonthly, 2)+" 元")
	summary.Set("年应纳税所得额", num.Format(annualTaxable, 2)+" 元")
	summary.Set("年应缴个税", num.Format(annual.tax, 2)+" 元")
	summary.Set("年到手收入", num.Format(totalNet, 2)+" 元")
	summary.Set("综合税负率", percent((annual.tax+bonusTax)/math.Max(salary*12+bonus, 1), 2))
	summary.Set("税率表来源", "SQLite tax_bracket 表（口径：monthly / annual）")

	return map[string]any{
		"summary":     summary,
		"bonusDetail": bonusInfo,
		"brackets":    rows,
	}, nil
}

type taxResult struct {
	tax       float64
	rate      float64
	deduction float64
}

// bracketTax 复刻前端 bracketTax：取第一个满足 taxable <= max 的区间，税额 = 应纳税所得额 × 税率 − 速算扣除数。
func bracketTax(taxable float64, brackets []store.Bracket) taxResult {
	if taxable <= 0 {
		return taxResult{}
	}
	chosen := brackets[len(brackets)-1]
	for _, item := range brackets {
		if item.Max == nil || taxable <= *item.Max {
			chosen = item
			break
		}
	}
	return taxResult{
		tax:       math.Max(0, taxable*chosen.Rate-chosen.Deduction),
		rate:      chosen.Rate,
		deduction: chosen.Deduction,
	}
}

func bracketRange(min float64, max *float64) string {
	if max == nil {
		return fmt.Sprintf("超过 %s 元", num.Format(min, 0))
	}
	return fmt.Sprintf("%s ~ %s 元", num.Format(min, 0), num.Format(*max, 0))
}

func maxPtr(value *float64, divisor float64) *float64 {
	if value == nil {
		return nil
	}
	scaled := *value / divisor
	return &scaled
}

func percent(ratio float64, digits int) string {
	return num.TrimFloat(num.Round(ratio*100, digits)) + "%"
}
