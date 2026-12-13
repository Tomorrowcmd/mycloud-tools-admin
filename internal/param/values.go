// Package param 把 GET/POST 入参统一收敛为 Values，并按与前端一致的语义做类型强转。
package param

import (
	"encoding/json"
	"io"
	"math"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"mycloud-tools-admin/internal/resp"
)

// Values 是一次请求的全部入参。GET 走 query string（值都是字符串），
// POST 走 JSON body（值可能是数字/布尔/数组），统一收敛到这里再按需强转，
// 语义与前端 lib/common.ts 的 asString / asInt / asBool 完全一致，
// 这样同一个工具在本地模式和后端模式下拿到的结果不会有差异。
type Values map[string]any

// maxBodyBytes 限制请求体大小，避免超大 payload 打爆内存。
const maxBodyBytes = 4 << 20

// trueTexts 列出视为真的文本写法，含中文「是」。
var trueTexts = map[string]struct{}{"true": {}, "1": {}, "yes": {}, "y": {}, "on": {}, "是": {}}

// falseTexts 列出视为假的文本写法，含中文「否」。
var falseTexts = map[string]struct{}{"false": {}, "0": {}, "no": {}, "n": {}, "off": {}, "否": {}}

// FromQuery 把全部 query 参数收进 Values。
func FromQuery(c *gin.Context) Values {
	query := c.Request.URL.Query()
	values := make(Values, len(query))
	for key, list := range query {
		// 同名参数只出现一次时存字符串，多次出现才存数组，与前端取值语义保持一致。
		if len(list) == 1 {
			values[key] = list[0]
			continue
		}
		values[key] = list
	}
	return values
}

// FromJSON 解析 JSON 请求体；空 body 视为无参数（前端示例请求就存在 {} 的情况）。
func FromJSON(c *gin.Context) (Values, error) {
	if c.Request.Body == nil {
		return Values{}, nil
	}
	body, err := io.ReadAll(io.LimitReader(c.Request.Body, maxBodyBytes))
	if err != nil {
		return nil, resp.BadParam("请求体读取失败")
	}
	if len(strings.TrimSpace(string(body))) == 0 {
		return Values{}, nil
	}
	values := Values{}
	if err := json.Unmarshal(body, &values); err != nil {
		return nil, resp.BadParam("请求体不是合法的 JSON 对象")
	}
	return values, nil
}

// String 对齐 asString：数组用逗号连接，数字与布尔转字符串，缺失时用默认值。
func (v Values) String(key string, def string) string {
	raw, exists := v[key]
	if !exists {
		return def
	}
	switch value := raw.(type) {
	case nil:
		return def
	case string:
		return value
	case bool:
		return strconv.FormatBool(value)
	case float64:
		return formatFloat(value)
	case json.Number:
		return value.String()
	case []any:
		parts := make([]string, 0, len(value))
		for _, item := range value {
			parts = append(parts, Values{"v": item}.String("v", ""))
		}
		return strings.Join(parts, ",")
	default:
		return def
	}
}

// Float 对齐 asNumber：无法解析时返回默认值。
func (v Values) Float(key string, def float64) float64 {
	raw, exists := v[key]
	if !exists || raw == nil {
		return def
	}
	switch value := raw.(type) {
	case float64:
		// NaN / Inf 不是合法业务数值，回退默认值。
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return def
		}
		return value
	case int:
		return float64(value)
	case int64:
		return float64(value)
	case json.Number:
		parsed, err := value.Float64()
		if err != nil {
			return def
		}
		return parsed
	case bool:
		if value {
			return 1
		}
		return 0
	default:
		text := strings.TrimSpace(v.String(key, ""))
		if text == "" {
			return def
		}
		parsed, err := strconv.ParseFloat(text, 64)
		if err != nil || math.IsNaN(parsed) || math.IsInf(parsed, 0) {
			return def
		}
		return parsed
	}
}

// Int 对齐 asInt：向零取整。
func (v Values) Int(key string, def int) int {
	return int(math.Trunc(v.Float(key, float64(def))))
}

// ClampInt 取整数并限制在 [min, max] 内，对齐 clamp(asInt(...), min, max)。
func (v Values) ClampInt(key string, def, min, max int) int {
	return clamp(v.Int(key, def), min, max)
}

// ClampFloat 取浮点数并限制在 [min, max] 内。
func (v Values) ClampFloat(key string, def, min, max float64) float64 {
	return math.Min(math.Max(v.Float(key, def), min), max)
}

// Bool 对齐 asBool：识别 true/1/yes/on/是 等写法，无法判断时用默认值。
func (v Values) Bool(key string, def bool) bool {
	raw, exists := v[key]
	if !exists {
		return def
	}
	switch value := raw.(type) {
	case nil:
		return def
	case bool:
		return value
	case float64:
		return value != 0
	case int:
		return value != 0
	case string:
		text := strings.ToLower(strings.TrimSpace(value))
		if text == "" {
			return def
		}
		if _, ok := trueTexts[text]; ok {
			return true
		}
		if _, ok := falseTexts[text]; ok {
			return false
		}
		return def
	default:
		return def
	}
}

// StringSlice 对齐 asStringArray：数组逐项转字符串，字符串按换行/中英文逗号分号切分。
func (v Values) StringSlice(key string, def []string) []string {
	raw, exists := v[key]
	if !exists || raw == nil {
		return def
	}
	if list, ok := raw.([]any); ok {
		out := make([]string, 0, len(list))
		for _, item := range list {
			out = append(out, Values{"v": item}.String("v", ""))
		}
		return out
	}
	text := strings.TrimSpace(v.String(key, ""))
	if text == "" {
		return def
	}
	fields := strings.FieldsFunc(text, func(r rune) bool {
		return r == '\n' || r == ',' || r == '，' || r == ';' || r == '；'
	})
	out := make([]string, 0, len(fields))
	for _, field := range fields {
		if trimmed := strings.TrimSpace(field); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	if len(out) == 0 {
		return def
	}
	return out
}

// Require 对齐 requireString：去空白后为空则抛 40001。
func (v Values) Require(key, label string) (string, error) {
	text := strings.TrimSpace(v.String(key, ""))
	if text == "" {
		return "", resp.MissingParam(label)
	}
	return text, nil
}

// RequireNumber 对齐 requireNumber：空值报缺失，非数字报格式错误。
func (v Values) RequireNumber(key, label string) (float64, error) {
	raw, exists := v[key]
	if !exists {
		return 0, resp.MissingParam(label)
	}
	switch value := raw.(type) {
	case nil:
		return 0, resp.MissingParam(label)
	case string:
		if strings.TrimSpace(value) == "" {
			return 0, resp.MissingParam(label)
		}
	}
	// 用 NaN 作为「解析失败」的哨兵值，与合法的 0 区分开。
	parsed := v.Float(key, math.NaN())
	if math.IsNaN(parsed) {
		return 0, resp.BadParam("%s必须是有效数字", label)
	}
	return parsed, nil
}

// clamp 把整数限制在 [min, max] 区间内。
func clamp(value, min, max int) int {
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}

// formatFloat 复刻 JS String(number)：整数不带小数点，其余去掉多余的零。
func formatFloat(value float64) string {
	if value == math.Trunc(value) && math.Abs(value) < 1e21 {
		return strconv.FormatInt(int64(value), 10)
	}
	return strconv.FormatFloat(value, 'f', -1, 64)
}
