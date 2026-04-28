// error.go
package gona

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// HTTPError 表示带 HTTP 状态码的业务错误
type HTTPError struct {
	Code    int    `json:"code"`    // HTTP 状态码 (400, 404, 500...)
	Message string `json:"message"` // 错误描述
	Err     error  `json:"-"`       // 内部原始错误（可选）
}

// 实现 error 接口
func (e *HTTPError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("HTTP %d: %s - %v", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("HTTP %d: %s", e.Code, e.Message)
}

// Unwrap 支持 errors.Is/As 链式查找
func (e *HTTPError) Unwrap() error {
	return e.Err
}

// NewHTTPError 创建新的 HTTP 错误
func NewHTTPError(code int, message string, err ...error) *HTTPError {
	he := &HTTPError{Code: code, Message: message}
	if len(err) > 0 && err[0] != nil {
		he.Err = err[0]
	}
	return he
}

// 预定义常用错误（方便快速返回）
var (
	ErrNotFound         = NewHTTPError(http.StatusNotFound, "resource not found")
	ErrBadRequest       = NewHTTPError(http.StatusBadRequest, "bad request")
	ErrUnauthorized     = NewHTTPError(http.StatusUnauthorized, "unauthorized")
	ErrForbidden        = NewHTTPError(http.StatusForbidden, "forbidden")
	ErrInternalServer   = NewHTTPError(http.StatusInternalServerError, "internal server error")
	ErrMethodNotAllowed = NewHTTPError(http.StatusMethodNotAllowed, "method not allowed")
)

// Context 扩展方法：直接中止请求并返回 JSON 错误响应
// 调用后应立即 return 避免继续执行后续逻辑
func (c *Context) AbortWithError(code int, message string, err ...error) {
	c.AbortWithStatusJSON(code, map[string]interface{}{
		"error":   message,
		"code":    code,
		"success": false,
	})
	// 可选：记录内部错误日志，但为保持零依赖，这里只做响应
}

// AbortWithStatusJSON 简洁版：中止并返回任意 JSON 数据
func (c *Context) AbortWithStatusJSON(code int, data interface{}) {
	c.Writer.Header().Set("Content-Type", "application/json")
	c.Writer.WriteHeader(code)
	// 忽略编码错误（实际可以记录，但生产环境可加 recover）
	json.NewEncoder(c.Writer).Encode(data)
	// 停止后续处理（需要路由/中间件检查标志，简易实现可用 panic + recover）
	// 这里采用设置一个标记（在 Context 中增加 Aborted 字段，由中间件检查）
	c.Aborted = true
}

// 需要在 Context 结构体中增加 Aborted 字段
// 见下方补充说明

// CheckAborted 中间件：如果请求已被中止，则停止执行后续处理
func (c *Context) IsAborted() bool {
	return c.Aborted
}

// 为了方便，同时提供简单的 Abort 方法（直接设置状态码，不返回 body）
func (c *Context) AbortWithStatus(code int) {
	c.Writer.WriteHeader(code)
	c.Aborted = true
	c.StatusCode = code
}
