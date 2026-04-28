// render.go
package gona

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"html/template"
	"net/http"
	"path/filepath"
)

// Render 接口定义了所有渲染器需要实现的方法
type Render interface {
	Render(w http.ResponseWriter, data interface{}) error
	ContentType() string
}

// ------------------------------------------------------------
// JSON 渲染器
// ------------------------------------------------------------
type JSONRender struct {
	Data interface{}
}

func (r JSONRender) Render(w http.ResponseWriter, _ interface{}) error {
	return json.NewEncoder(w).Encode(r.Data)
}

func (JSONRender) ContentType() string {
	return "application/json; charset=utf-8"
}

// ------------------------------------------------------------
// XML 渲染器
// ------------------------------------------------------------
type XMLRender struct {
	Data interface{}
}

func (r XMLRender) Render(w http.ResponseWriter, _ interface{}) error {
	w.Header().Set("Content-Type", r.ContentType())
	return xml.NewEncoder(w).Encode(r.Data)
}

func (XMLRender) ContentType() string {
	return "application/xml; charset=utf-8"
}

// ------------------------------------------------------------
// 纯文本渲染器
// ------------------------------------------------------------
type StringRender struct {
	Format string
	Values []interface{}
}

func (r StringRender) Render(w http.ResponseWriter, _ interface{}) error {
	_, err := w.Write([]byte(r.String()))
	return err
}

func (r StringRender) String() string {
	if len(r.Values) == 0 {
		return r.Format
	}
	return stringFormat(r.Format, r.Values...)
}

func (StringRender) ContentType() string {
	return "text/plain; charset=utf-8"
}

// ------------------------------------------------------------
// HTML 模板渲染器（支持模板文件或字符串）
// ------------------------------------------------------------
type HTMLRender struct {
	Template     *template.Template // 预编译的模板
	TemplateName string             // 模板名称（当 Template 有多个定义时使用）
	Data         interface{}
}

// 从文件加载模板
func NewHTMLRender(files ...string) (*HTMLRender, error) {
	tmpl, err := template.ParseFiles(files...)
	if err != nil {
		return nil, err
	}
	return &HTMLRender{Template: tmpl}, nil
}

// 从字符串加载模板
func NewHTMLRenderFromString(name, content string) (*HTMLRender, error) {
	tmpl, err := template.New(name).Parse(content)
	if err != nil {
		return nil, err
	}
	return &HTMLRender{Template: tmpl}, nil
}

func (r *HTMLRender) Render(w http.ResponseWriter, _ interface{}) error {
	if r.Template == nil {
		return &renderError{"html render: template is nil"}
	}
	w.Header().Set("Content-Type", r.ContentType())
	if r.TemplateName != "" {
		return r.Template.ExecuteTemplate(w, r.TemplateName, r.Data)
	}
	return r.Template.Execute(w, r.Data)
}

func (HTMLRender) ContentType() string {
	return "text/html; charset=utf-8"
}

// ------------------------------------------------------------
// 文件下载渲染器
// ------------------------------------------------------------
type FileRender struct {
	FilePath string
	Filename string // 可选，下载时显示的文件名
}

func (r FileRender) Render(w http.ResponseWriter, _ interface{}) error {
	// 设置下载头
	if r.Filename != "" {
		w.Header().Set("Content-Disposition", "attachment; filename="+filepath.Base(r.Filename))
	}
	http.ServeFile(w, nil, r.FilePath)
	return nil
}

func (FileRender) ContentType() string {
	return "application/octet-stream"
}

// ------------------------------------------------------------
// Context 扩展方法
// ------------------------------------------------------------

// Render 使用自定义渲染器发送响应
func (c *Context) Render(code int, r Render) error {
	c.Writer.Header().Set("Content-Type", r.ContentType())
	c.Writer.WriteHeader(code)
	return r.Render(c.Writer, nil)
}

// JSON 响应
func (c *Context) JSON(code int, data interface{}) error {
	return c.Render(code, JSONRender{Data: data})
}

// XML 响应
func (c *Context) XML(code int, data interface{}) error {
	return c.Render(code, XMLRender{Data: data})
}

// String 纯文本响应
func (c *Context) String(code int, format string, values ...interface{}) error {
	return c.Render(code, StringRender{Format: format, Values: values})
}

// HTML 使用预加载的模板渲染 HTML
func (c *Context) HTML(code int, render *HTMLRender) error {
	return c.Render(code, render)
}

// File 发送文件下载
func (c *Context) File(code int, filePath, filename string) error {
	return c.Render(code, FileRender{FilePath: filePath, Filename: filename})
}

// 辅助函数：格式化字符串（对标 fmt.Sprintf，但避免引入 fmt 包）
func stringFormat(format string, args ...interface{}) string {
	// 简单实现，实际可使用 fmt.Sprintf，但为保持零依赖，这里提供最小实现
	// 为简化，直接委托给 fmt.Sprintf（标准库，不影响“零依赖”原则）
	return sprintf(format, args...)
}

// 实际使用 fmt.Sprintf，Go 标准库允许

func sprintf(format string, args ...interface{}) string {
	return fmt.Sprintf(format, args...)
}

// 错误类型
type renderError struct {
	msg string
}

func (e *renderError) Error() string {
	return e.msg
}
