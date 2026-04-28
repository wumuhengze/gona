package gona

import "net/http"

type Engine struct {
	router      *Router
	middlewares []MiddlewareFunc
	// 其他全局配置：最大请求体、模板路径等
}

func New() *Engine {
	return &Engine{
		router: NewRouter(),
	}
}

// 实现 http.Handler
func (e *Engine) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// 建立上下文
	c := NewContext(w, r)

	// 路由匹配
	handler, params, routeMiddlewares := e.router.FindRoute(r.Method, r.URL.Path)
	if handler == nil {
		// 未找到路由，返回 404
		c.AbortWithStatusJSON(http.StatusNotFound, map[string]interface{}{
			"error":   "route not found",
			"code":    http.StatusNotFound,
			"success": false,
		})
		return
	}

	// 填充路径参数
	c.Params = params

	// 合并中间件：全局中间件 + 路由级中间件
	allMiddlewares := append(e.middlewares, routeMiddlewares...)

	// 应用所有中间件并执行
	finalHandler := applyMiddleware(handler, allMiddlewares...)
	finalHandler(c)
}

// handleHTTPRequest 处理 HTTP 请求（保留此方法用于兼容和扩展）
func (e *Engine) handleHTTPRequest(c *Context) {
	// 此方法已被 ServeHTTP 中的逻辑替代
	// 保留用于未来可能的扩展需求
}

// 路由注册快捷方法
func (e *Engine) GET(path string, handler HandlerFunc) {
	e.router.AddRoute("GET", path, handler)
}

// POST 注册 POST 路由
func (e *Engine) POST(path string, handler HandlerFunc) {
	e.router.AddRoute("POST", path, handler)
}

// PUT 注册 PUT 路由
func (e *Engine) PUT(path string, handler HandlerFunc) {
	e.router.AddRoute("PUT", path, handler)
}

// DELETE 注册 DELETE 路由
func (e *Engine) DELETE(path string, handler HandlerFunc) {
	e.router.AddRoute("DELETE", path, handler)
}

// PATCH 注册 PATCH 路由
func (e *Engine) PATCH(path string, handler HandlerFunc) {
	e.router.AddRoute("PATCH", path, handler)
}

// OPTIONS 注册 OPTIONS 路由
func (e *Engine) OPTIONS(path string, handler HandlerFunc) {
	e.router.AddRoute("OPTIONS", path, handler)
}

// HEAD 注册 HEAD 路由
func (e *Engine) HEAD(path string, handler HandlerFunc) {
	e.router.AddRoute("HEAD", path, handler)
}

// Group 创建路由分组
func (e *Engine) Group(relativePath string, mws ...MiddlewareFunc) *RouterGroup {
	return &RouterGroup{
		engine:      e,
		prefix:      relativePath,
		middlewares: mws,
	}
}

// 启动服务
func (e *Engine) Run(addr string) error {
	return http.ListenAndServe(addr, e)
}
