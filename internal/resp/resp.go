package resp

import (
	"bytes"
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"
)

// 业务错误码，与前端《API 接口文档》1.2 节保持一致。
const (
	CodeOK             = 0
	CodeMissingParam   = 40001
	CodeBadParam       = 40002
	CodeOutOfRange     = 40003
	CodeInternal       = 50001
	CodeUpstreamFailed = 50002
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

func NewKV() *KV {
	return &KV{values: make(map[string]string)}
}

// Set 追加或原地覆盖一个键值对，返回自身以便链式调用。
func (kv *KV) Set(key, value string) *KV {
	if kv.values == nil {
		kv.values = make(map[string]string)
	}
	if _, exists := kv.values[key]; !exists {
		kv.keys = append(kv.keys, key)
	}
	kv.values[key] = value
	return kv
}

func (kv *KV) Get(key string) string {
	if kv.values == nil {
		return ""
	}
	return kv.values[key]
}

func (kv *KV) Len() int {
	return len(kv.keys)
}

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
