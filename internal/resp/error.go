package resp

import (
	"errors"
	"fmt"
	"net/http"
)

// Error 是面向用户的业务错误。Message 会被前端直接展示，必须是可读中文。
type Error struct {
	HTTPStatus int
	Code       int
	Message    string
	cause      error // 触发本错误的底层错误，可为 nil。
}

// Error 实现 error 接口，带底层错误时一并输出，便于日志定位。
func (e *Error) Error() string {
	if e.cause != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.cause)
	}
	return e.Message
}

// Unwrap 暴露底层错误，供 errors.Is / errors.As 链式判断。
func (e *Error) Unwrap() error { return e.cause }

// MissingParam 参数缺失，对应 40001。
func MissingParam(label string) *Error {
	return &Error{HTTPStatus: http.StatusBadRequest, Code: CodeMissingParam, Message: "请填写" + label}
}

// BadParam 参数格式错误，对应 40002。
func BadParam(format string, args ...any) *Error {
	return &Error{HTTPStatus: http.StatusBadRequest, Code: CodeBadParam, Message: fmt.Sprintf(format, args...)}
}

// OutOfRange 参数超出取值范围，对应 40003。
func OutOfRange(format string, args ...any) *Error {
	return &Error{HTTPStatus: http.StatusBadRequest, Code: CodeOutOfRange, Message: fmt.Sprintf(format, args...)}
}

// Internal 服务端内部错误，对应 50001。cause 只写日志，不外泄给前端。
func Internal(cause error) *Error {
	message := "服务器内部错误"
	if cause != nil {
		message = fmt.Sprintf("服务器内部错误：%v", cause)
	}
	return &Error{HTTPStatus: http.StatusInternalServerError, Code: CodeInternal, Message: message, cause: cause}
}

// Upstream 依赖的第三方服务不可用，对应 50002，使用 502 便于前端识别。
func Upstream(format string, args ...any) *Error {
	return &Error{
		HTTPStatus: http.StatusBadGateway,
		Code:       CodeUpstreamFailed,
		Message:    fmt.Sprintf(format, args...),
	}
}

// From 把任意 error 归一化为 *Error：已经是业务错误的原样返回，否则包装成 50001。
func From(err error) *Error {
	var bizErr *Error
	if errors.As(err, &bizErr) {
		return bizErr
	}
	return Internal(err)
}
