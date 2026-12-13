// Package resp 定义全站统一的响应信封、业务错误码与有序键值对结构。
package resp

import (
	"bytes"
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"
)

// 业务错误码，与前端《API 接口文档》1.2 节保持一致。
const (
	CodeOK             = 0     // CodeOK 成功，前端仅在 code === 0 时继续流程。
	CodeMissingParam   = 40001 // CodeMissingParam 必填参数缺失。
	CodeBadParam       = 40002 // CodeBadParam 参数格式错误。
	CodeOutOfRange     = 40003 // CodeOutOfRange 参数超出取值范围。
	CodeInternal       = 50001 // CodeInternal 服务器内部错误。
	CodeUpstreamFailed = 50002 // CodeUpstreamFailed 依赖的第三方服务不可用。
)

// Envelope 是全站统一响应包装，前端 unwrap() 依赖 code === 0 判断成功。
type Envelope struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data"`
}

// OK 写入成功响应。data 为 nil 时输出空对象，避免前端拿到 null。
func OK(c *gin.Context, data any) {
	if data == nil {
		data = gin.H{}
	}
	c.JSON(http.StatusOK, Envelope{Code: CodeOK, Message: "ok", Data: data})
}

// Fail 按业务错误写入响应，HTTP 状态码取 Error.HTTPStatus。
func Fail(c *gin.Context, err *Error) {
	c.JSON(err.HTTPStatus, Envelope{Code: err.Code, Message: err.Message, Data: gin.H{}})
}

// KV 是保持插入顺序的字符串键值对，用于前端 kind = 'kv' 的结果块。
// Go 的 map 序列化会按 key 排序，中文字段顺序会乱，因此自建有序结构。
type KV struct {
	keys   []string
	values map[string]string
}

// NewKV 创建空的有序键值对。
func NewKV() *KV {
	return &KV{values: make(map[string]string)}
}

// Set 追加或原地覆盖一个键值对，返回自身以便链式调用。
func (kv *KV) Set(key, value string) *KV {
	// 允许零值 KV 直接使用，不必先调用 NewKV。
	if kv.values == nil {
		kv.values = make(map[string]string)
	}
	if _, exists := kv.values[key]; !exists {
		kv.keys = append(kv.keys, key)
	}
	kv.values[key] = value
	return kv
}

// Get 按键取值，键不存在或 KV 为零值时返回空字符串。
func (kv *KV) Get(key string) string {
	if kv.values == nil {
		return ""
	}
	return kv.values[key]
}

// Len 返回键值对数量。
func (kv *KV) Len() int {
	return len(kv.keys)
}

// MarshalJSON 手动按插入顺序拼接 JSON：encoding/json 序列化 map 时会按 key 排序，顺序会被打乱。
func (kv *KV) MarshalJSON() ([]byte, error) {
	if len(kv.keys) == 0 {
		return []byte("{}"), nil
	}
	var buf bytes.Buffer
	buf.WriteByte('{')
	for i, key := range kv.keys {
		if i > 0 {
			buf.WriteByte(',')
		}
		encodedKey, err := json.Marshal(key)
		if err != nil {
			return nil, err
		}
		encodedValue, err := json.Marshal(kv.values[key])
		if err != nil {
			return nil, err
		}
		buf.Write(encodedKey)
		buf.WriteByte(':')
		buf.Write(encodedValue)
	}
	buf.WriteByte('}')
	return buf.Bytes(), nil
}
