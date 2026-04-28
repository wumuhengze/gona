// router.go
package gona

import (
	"strings"
)

// Router 路由管理器
type Router struct {
	trees map[string]*node // key: HTTP method (GET, POST, ...)
}

// node 路由树节点（按段分割的树结构）
type node struct {
	path        string           // 当前节点的路径片段（如 "user", ":id", "*file"）
	handler     HandlerFunc      // 叶子节点的处理函数（非叶子节点为 nil）
	middlewares []MiddlewareFunc // 路由专属中间件（由 RouterGroup 累积）
	children    []*node          // 子节点
	isParam     bool             // 是否为参数节点（:id 形式）
	isWild      bool             // 是否为通配符节点（*file 形式）
	paramName   string           // 参数名（如 "id"）或通配符名（如 "file"）
}

// NewRouter 创建路由器实例
func NewRouter() *Router {
	return &Router{
		trees: make(map[string]*node),
	}
}

// AddRoute 注册路由，method: GET/POST..., path: /user/:id, handler: 处理函数
func (r *Router) AddRoute(method, path string, handler HandlerFunc) {
	r.AddRouteWithMiddleware(method, path, handler, nil)
}

// AddRouteWithMiddleware 注册路由并附加中间件（按路径段分割插入）
func (r *Router) AddRouteWithMiddleware(method, path string, handler HandlerFunc, middlewares []MiddlewareFunc) {
	// 确保方法对应树存在
	if r.trees[method] == nil {
		r.trees[method] = &node{}
	}
	root := r.trees[method]

	// 清理路径
	path = cleanPath(path)

	// 按 '/' 分割路径为段
	segments := splitPath(path)

	// 逐段插入（从索引0开始）
	for _, segment := range segments {
		// 查找或创建子节点
		var childNode *node
		for _, child := range root.children {
			if child.path == segment {
				childNode = child
				break
			}
		}

		if childNode == nil {
			// 创建新节点
			childNode = &node{path: segment}
			childNode.parseParamInfo()
			root.children = append(root.children, childNode)
		}

		root = childNode
	}

	// 在最后一个节点设置 handler
	root.handler = handler
	root.middlewares = middlewares
}

// splitPath 将路径分割为段数组
// 例如: "/user/:id/profile" -> ["user", ":id", "profile"]
func splitPath(path string) []string {
	if path == "/" {
		return []string{"/"}
	}

	// 去除首尾斜杠
	path = strings.Trim(path, "/")
	if path == "" {
		return []string{"/"}
	}

	return strings.Split(path, "/")
}

// FindRoute 查找路由，返回 HandlerFunc、路径参数映射和中间件
func (r *Router) FindRoute(method, path string) (HandlerFunc, map[string]string, []MiddlewareFunc) {
	root := r.trees[method]
	if root == nil {
		return nil, nil, nil
	}
	path = cleanPath(path)
	params := make(map[string]string)

	// 按段分割路径并查找（从根节点的子节点开始）
	segments := splitPath(path)
	handler, middlewares := root.findSegments(segments, params, 0)
	return handler, params, middlewares
}

// findSegments 按路径段数组查找路由（从当前节点的子节点中查找）
func (n *node) findSegments(segments []string, params map[string]string, index int) (HandlerFunc, []MiddlewareFunc) {
	if index >= len(segments) {
		// 所有段都匹配完成，返回当前节点的 handler
		return n.handler, n.middlewares
	}

	currentSegment := segments[index]

	// 在当前节点的子节点中查找
	for _, child := range n.children {
		// 精确匹配
		if child.path == currentSegment {
			if handler, middlewares := child.findSegments(segments, params, index+1); handler != nil {
				return handler, middlewares
			}
		}
		// 参数节点匹配（:param）
		if child.isParam && !child.isWild {
			params[child.paramName] = currentSegment
			if handler, middlewares := child.findSegments(segments, params, index+1); handler != nil {
				return handler, middlewares
			}
			// 回溯：删除参数
			delete(params, child.paramName)
		}
		// 通配符节点匹配（*wildcard）- 匹配剩余所有段
		if child.isWild {
			// 将剩余所有段组合为通配符值
			wildcardValue := strings.Join(segments[index:], "/")
			params[child.paramName] = wildcardValue
			return child.handler, child.middlewares
		}
	}

	return nil, nil
}

// parseParamInfo 解析节点路径，判断是否为参数节点或通配符节点
func (n *node) parseParamInfo() {
	if len(n.path) == 0 {
		return
	}
	if n.path[0] == ':' {
		n.isParam = true
		n.paramName = n.path[1:]
	} else if n.path[0] == '*' {
		n.isWild = true
		n.paramName = n.path[1:]
	}
}

// cleanPath 规范化路径：首尾 / 处理，去除多余斜杠
func cleanPath(path string) string {
	if path == "" {
		return "/"
	}
	// 保证以 / 开头
	if path[0] != '/' {
		path = "/" + path
	}
	// 去除末尾 /，但保留根路径 "/"
	if len(path) > 1 && path[len(path)-1] == '/' {
		path = path[:len(path)-1]
	}
	return path
}
