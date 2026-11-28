package num

import (
	"math"
	"strconv"
	"strings"
)

// jsEpsilon 取 JS 的 Number.EPSILON，保证与前端 round() 的补偿量一致。
const jsEpsilon = 2.220446049250313e-16

// Round 按小数位四舍五入，对齐前端 lib/common.ts 的 round()，
// 通过补偿 epsilon 规避 1.005 保留两位变成 1.00 的浮点陷阱。
func Round(value float64, digits int) float64 {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return value
	}
	factor := math.Pow(10, float64(digits))
	sign := 1.0
	if value < 0 {
		sign = -1.0
	}
	return math.Round((value+jsEpsilon*sign)*factor) / factor
}

// Format 等价于 toLocaleString('zh-CN', {minimumFractionDigits: d, maximumFractionDigits: d})：
// 千分位分组并固定保留 d 位小数。
func Format(value float64, digits int) string {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return strconv.FormatFloat(value, 'g', -1, 64)
	}
	return Group(strconv.FormatFloat(Round(value, digits), 'f', digits, 64))
}

// Group 给数字字符串加千分位分隔符，保留原有小数位，对齐前端 thousands()。
func Group(text string) string {
	text = strings.TrimSpace(text)
	negative := strings.HasPrefix(text, "-")
	if negative {
		text = text[1:]
	}
	intPart, decPart := text, ""
	if dot := strings.IndexByte(text, '.'); dot >= 0 {
		intPart, decPart = text[:dot], text[dot:]
	}
	var builder strings.Builder
	lead := len(intPart) % 3
	if lead == 0 {
		lead = 3
	}
	if lead > len(intPart) {
		lead = len(intPart)
	}
	builder.WriteString(intPart[:lead])
	for i := lead; i < len(intPart); i += 3 {
		builder.WriteByte(',')
		builder.WriteString(intPart[i : i+3])
	}
	if negative {
		return "-" + builder.String() + decPart
	}
	return builder.String() + decPart
}

// TrimFloat 输出不带多余零的数值字符串，等价于 JS 的 String(number)。
func TrimFloat(value float64) string {
	if value == math.Trunc(value) && math.Abs(value) < 1e15 {
		return strconv.FormatInt(int64(value), 10)
	}
	return strconv.FormatFloat(value, 'f', -1, 64)
}

// Percent 输出形如 12.5% 的字符串。
func Percent(value float64, digits int) string {
	return TrimFloat(Round(value, digits)) + "%"
}
