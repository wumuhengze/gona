// group.go
package gona

// RouterGroup 表示一组共享前缀和中间件的路由
type RouterGroup struct {
	engine      *Engine          // 指向全局引擎
	prefix      string           // 路由前缀，如 "/api/v1"
	middlewares []MiddlewareFunc // 分组专属中间件
}

// Group 创建一个新的子分组，相对路径会附加到当前前缀
// 可选参数 mws 为仅应用于新分组的中间件
func (g *RouterGroup) Group(relativePath string, mws ...MiddlewareFunc) *RouterGroup {
	newGroup := &RouterGroup{
		engine:      g.engine,
		prefix:      g.prefix + relativePath,
		middlewares: append(g.middlewares, mws...),
	}
	return newGroup
}

// Use 为当前分组添加中间件（影响该分组及其所有子分组）
func (g *RouterGroup) Use(mws ...MiddlewareFunc) {
	g.middlewares = append(g.middlewares, mws...)
}

// handle 内部方法：拼接完整路径并调用引擎的路由注册（包含中间件）
func (g *RouterGroup) handle(method, path string, handler HandlerFunc) {
	fullPath := g.prefix + path
	g.engine.router.AddRouteWithMiddleware(method, fullPath, handler, g.middlewares)
}

// ----- HTTP 方法快捷注册 -----

func (g *RouterGroup) GET(path string, handler HandlerFunc) {
	g.handle("GET", path, handler)
}

func (g *RouterGroup) POST(path string, handler HandlerFunc) {
	g.handle("POST", path, handler)
}

func (g *RouterGroup) PUT(path string, handler HandlerFunc) {
	g.handle("PUT", path, handler)
}

func (g *RouterGroup) DELETE(path string, handler HandlerFunc) {
	g.handle("DELETE", path, handler)
}

func (g *RouterGroup) PATCH(path string, handler HandlerFunc) {
	g.handle("PATCH", path, handler)
}

func (g *RouterGroup) OPTIONS(path string, handler HandlerFunc) {
	g.handle("OPTIONS", path, handler)
}

func (g *RouterGroup) HEAD(path string, handler HandlerFunc) {
	g.handle("HEAD", path, handler)
}

// Any 注册一个路由到所有 HTTP 方法（通常用于测试或健康检查）
func (g *RouterGroup) Any(path string, handler HandlerFunc) {
	methods := []string{"GET", "POST", "PUT", "DELETE", "PATCH", "OPTIONS", "HEAD"}
	for _, method := range methods {
		g.handle(method, path, handler)
	}
}
