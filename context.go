package gona

import (
	"context"
	"net/http"
)

type HandlerFunc func(*Context)

type Context struct {
	Writer     http.ResponseWriter
	Request    *http.Request
	Params     map[string]string // 路径参数，如 /user/:id
	StatusCode int
	Aborted    bool // 标记请求是否被中止
	ctx        context.Context // 嵌入标准 context，支持超时和值传递
}

func NewContext(w http.ResponseWriter, r *http.Request) *Context {
	return &Context{
		Writer:  w,
		Request: r,
		ctx:     r.Context(), // 使用请求自带的 context
	}
}

// 委托调用标准 context.Context 接口方法
func (c *Context) Deadline() (deadline interface{}, ok bool) {
	return c.ctx.Deadline()
}

func (c *Context) Done() <-chan struct{} {
	return c.ctx.Done()
}

func (c *Context) Err() error {
	return c.ctx.Err()
}

func (c *Context) Value(key interface{}) interface{} {
	return c.ctx.Value(key)
}

func (c *Context) Status(code int) {
	c.StatusCode = code
	c.Writer.WriteHeader(code)
}
