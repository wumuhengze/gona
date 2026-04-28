// middleware.go
package gona

import (
	"crypto/rand"
	"encoding/hex"
	"go.uber.org/zap"
	"time"
)

// MiddlewareFunc 中间件函数签名：接收一个 HandlerFunc，返回一个新的 HandlerFunc
type MiddlewareFunc func(HandlerFunc) HandlerFunc

// applyMiddleware 将一组中间件按顺序应用到原始 handler 上（洋葱模型）
// 中间件执行顺序：第一个添加的中间件在最外层（最先执行，最后结束）
func applyMiddleware(handler HandlerFunc, middlewares ...MiddlewareFunc) HandlerFunc {
	// 从最后一个中间件开始向前包装，保证中间件的执行顺序与传入顺序一致
	for i := len(middlewares) - 1; i >= 0; i-- {
		handler = middlewares[i](handler)
	}
	return handler
}

// Use 为 Engine 添加全局中间件（通常在 New 之后调用）
func (e *Engine) Use(mws ...MiddlewareFunc) {
	e.middlewares = append(e.middlewares, mws...)
}

// ------------------------------------------------------------
// 内置中间件
// ------------------------------------------------------------

// Logger 中间件：使用 Zap 记录请求方法、路径、耗时和状态码（彩色输出）
func Logger() MiddlewareFunc {
	return func(next HandlerFunc) HandlerFunc {
		return func(c *Context) {
			start := time.Now()
			// 执行后续处理
			next(c)
			// 记录请求日志
			c.LogRequest(start)
		}
	}
}

// Recovery 中间件：捕获 panic，使用 Zap 记录错误并返回 500 Internal Server Error
func Recovery() MiddlewareFunc {
	return func(next HandlerFunc) HandlerFunc {
		return func(c *Context) {
			defer func() {
				if r := recover(); r != nil {
					// 使用 Zap 记录 panic 信息
					Error("PANIC recovered",
						zap.Any("panic_value", r),
						zap.String("method", c.Request.Method),
						zap.String("path", c.Request.URL.Path),
					)
					// 返回 500 错误
					c.AbortWithStatusJSON(500, map[string]interface{}{
						"error":   "Internal Server Error",
						"message": "unexpected panic occurred",
						"code":    500,
					})
				}
			}()
			next(c)
		}
	}
}

// generateUUID 生成一个简单的 UUID v4（使用 crypto/rand 保证唯一性）
func generateUUID() string {
	uuid := make([]byte, 16)
	_, err := rand.Read(uuid)
	if err != nil {
		// 回退到时间戳方案（极罕见情况）
		return time.Now().UTC().Format("20060102150405.000000000")
	}

	// 设置 UUID v4 版本和变体
	uuid[6] = (uuid[6] & 0x0f) | 0x40 // Version 4
	uuid[8] = (uuid[8] & 0x3f) | 0x80 // Variant RFC 4122

	// 格式化为标准 UUID 字符串
	return hex.EncodeToString(uuid[:4]) + "-" +
		hex.EncodeToString(uuid[4:6]) + "-" +
		hex.EncodeToString(uuid[6:8]) + "-" +
		hex.EncodeToString(uuid[8:10]) + "-" +
		hex.EncodeToString(uuid[10:])
}

// RequestID 中间件：为每个请求生成唯一 ID（使用 UUID v4）
// 生成的 ID 可以通过 c.Value("request_id") 获取（如果 Context 支持存储）
// 优先使用客户端提供的 X-Request-ID，否则生成新的 UUID
func RequestID() MiddlewareFunc {
	return func(next HandlerFunc) HandlerFunc {
		return func(c *Context) {
			// 尝试从请求头中获取已有的 Request-ID
			rid := c.Request.Header.Get("X-Request-ID")
			if rid == "" {
				// 生成 UUID v4
				rid = generateUUID()
			}
			// 设置响应头，方便客户端追踪
			c.Writer.Header().Set("X-Request-ID", rid)
			next(c)
		}
	}
}

// BasicAuth 中间件：简单的 HTTP Basic Auth 验证
// 参数 authFunc 用于验证用户名密码，返回 true 表示通过
func BasicAuth(authFunc func(username, password string) bool) MiddlewareFunc {
	return func(next HandlerFunc) HandlerFunc {
		return func(c *Context) {
			username, password, ok := c.Request.BasicAuth()
			if !ok || !authFunc(username, password) {
				c.Writer.Header().Set("WWW-Authenticate", `Basic realm="Restricted"`)
				c.AbortWithStatusJSON(401, map[string]interface{}{
					"error": "unauthorized",
				})
				return
			}
			next(c)
		}
	}
}

// CORS 中间件：允许跨域请求（优化版，使用 map 提升查找性能）
func CORS(allowedOrigins ...string) MiddlewareFunc {
	// 将白名单转换为 map 以实现 O(1) 查找
	originMap := make(map[string]bool, len(allowedOrigins))
	for _, origin := range allowedOrigins {
		originMap[origin] = true
	}

	return func(next HandlerFunc) HandlerFunc {
		return func(c *Context) {
			origin := c.Request.Header.Get("Origin")

			// 如果 allowedOrigins 为空则允许所有，否则检查白名单
			if len(originMap) == 0 {
				c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
			} else {
				if originMap[origin] {
					c.Writer.Header().Set("Access-Control-Allow-Origin", origin)
				}
			}

			c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, PATCH, OPTIONS")
			c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

			if c.Request.Method == "OPTIONS" {
				c.AbortWithStatus(204) // 无内容
				return
			}
			next(c)
		}
	}
}
