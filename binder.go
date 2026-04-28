// binder.go
package gona

import (
	"encoding/json"
	"io"
	"reflect"
	"strconv"
	"strings"
)

// DefaultMaxBodySize 默认最大请求体大小（10MB）
const DefaultMaxBodySize = 10 << 20 // 10 MB

// BindJSON 将 JSON 请求体解析到 obj 指针（带大小限制，防止 DoS 攻击）
func (c *Context) BindJSON(obj interface{}) error {
	return c.BindJSONWithLimit(obj, DefaultMaxBodySize)
}

// BindJSONWithLimit 将 JSON 请求体解析到 obj 指针，并指定最大字节数
func (c *Context) BindJSONWithLimit(obj interface{}, maxBytes int64) error {
	defer c.Request.Body.Close()

	// 使用 LimitReader 限制读取的字节数
	limitedReader := io.LimitReader(c.Request.Body, maxBytes)
	body, err := io.ReadAll(limitedReader)
	if err != nil {
		return err
	}

	// 检查是否超出限制
	if int64(len(body)) >= maxBytes {
		return &bindError{"request body too large"}
	}

	return json.Unmarshal(body, obj)
}

// BindQuery 将 URL 查询参数绑定到结构体，支持 `query` tag
// 示例：
//   type Filter struct {
//       Page int    `query:"page"`
//       Size int    `query:"size"`
//       Sort string `query:"sort"`
//   }
func (c *Context) BindQuery(obj interface{}) error {
	val := reflect.ValueOf(obj)
	if val.Kind() != reflect.Ptr || val.IsNil() {
		return &bindError{"non-pointer or nil argument"}
	}
	val = val.Elem()
	if val.Kind() != reflect.Struct {
		return &bindError{"non-struct argument"}
	}

	query := c.Request.URL.Query()
	typ := val.Type()

	for i := 0; i < val.NumField(); i++ {
		field := val.Field(i)
		fieldType := typ.Field(i)

		tag := fieldType.Tag.Get("query")
		if tag == "" {
			tag = strings.ToLower(fieldType.Name)
		}
		if tag == "-" {
			continue
		}

		raw := query.Get(tag)
		if raw == "" {
			continue
		}

		if err := setFieldValue(field, raw); err != nil {
			return err
		}
	}
	return nil
}

// Param 获取路径参数（通常放在 context.go，这里仅为完整性给出实现）
// 实际使用时，确保 Context 有 Params map[string]string 字段
func (c *Context) Param(key string) string {
	if c.Params == nil {
		return ""
	}
	return c.Params[key]
}

// setFieldValue 将字符串值设置到反射字段中，支持基础类型
func setFieldValue(field reflect.Value, raw string) error {
	switch field.Kind() {
	case reflect.String:
		field.SetString(raw)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		v, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return err
		}
		field.SetInt(v)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		v, err := strconv.ParseUint(raw, 10, 64)
		if err != nil {
			return err
		}
		field.SetUint(v)
	case reflect.Float32, reflect.Float64:
		v, err := strconv.ParseFloat(raw, 64)
		if err != nil {
			return err
		}
		field.SetFloat(v)
	case reflect.Bool:
		v, err := strconv.ParseBool(raw)
		if err != nil {
			return err
		}
		field.SetBool(v)
	default:
		return &bindError{"unsupported field type: " + field.Type().String()}
	}
	return nil
}

// bindError 简单的绑定错误
type bindError struct {
	msg string
}

func (e *bindError) Error() string {
	return "bind: " + e.msg
}
