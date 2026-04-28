# Gona Web 框架使用文档

Gona 是一个轻量级、高性能的 Go Web 框架，提供路由管理、中间件支持、请求绑定和响应渲染等功能。

## 目录

- [安装](#安装)
- [快速开始](#快速开始)
- [核心概念](#核心概念)
  - [Engine](#engine)
  - [Context](#context)
  - [Router](#router)
- [路由](#路由)
  - [基本路由](#基本路由)
  - [路径参数](#路径参数)
  - [通配符路由](#通配符路由)
  - [路由分组](#路由分组)
- [中间件](#中间件)
  - [全局中间件](#全局中间件)
  - [分组中间件](#分组中间件)
  - [内置中间件](#内置中间件)
  - [自定义中间件](#自定义中间件)
- [请求处理](#请求处理)
  - [JSON 绑定](#json-绑定)
  - [查询参数绑定](#查询参数绑定)
  - [路径参数获取](#路径参数获取)
- [响应渲染](#响应渲染)
  - [JSON 响应](#json-响应)
  - [XML 响应](#xml-响应)
  - [文本响应](#文本响应)
  - [HTML 模板](#html-模板)
  - [文件下载](#文件下载)
- [错误处理](#错误处理)
  - [HTTP 错误](#http-错误)
  - [Panic 恢复](#panic-恢复)
- [完整示例](#完整示例)

---

## 安装

```bash
go get github.com/wumuhengze/gona
```

或在 `go.mod` 中添加：

```go
require github.com/wumuhengze/gona latest
```

---

## 快速开始

```go
package main

import (
    "github.com/wumuhengze/gona"
)

func main() {
    // 创建引擎实例
    app := gona.New()

    // 注册路由
    app.GET("/hello", func(c *gona.Context) {
        c.String(200, "Hello, Gona!")
    })

    // 启动服务
    app.Run(":8080")
}
```

访问 `http://localhost:8080/hello` 即可看到响应。

---

## 核心概念

### Engine

Engine 是 Gona 的核心结构体，负责管理路由、中间件和处理 HTTP 请求。

```go
app := gona.New()
```

主要方法：
- `GET/POST/PUT/DELETE/PATCH/OPTIONS/HEAD(path, handler)` - 注册路由
- `Group(prefix, middlewares...)` - 创建路由分组
- `Use(middlewares...)` - 添加全局中间件
- `Run(addr)` - 启动 HTTP 服务器

### Context

Context 封装了 HTTP 请求和响应的所有信息，在处理器函数中使用。

```go
func handler(c *gona.Context) {
    // c.Request - 原始 HTTP 请求
    // c.Writer - HTTP 响应写入器
    // c.Params - 路径参数映射
    // c.StatusCode - 响应状态码
}
```

主要方法：
- `Param(key)` - 获取路径参数
- `BindJSON(obj)` - 绑定 JSON 请求体
- `BindQuery(obj)` - 绑定查询参数
- `JSON(code, data)` - 返回 JSON 响应
- `String(code, format, values...)` - 返回文本响应
- `AbortWithError(code, message)` - 中止请求并返回错误

### Router

Router 使用基于前缀树的路由算法，支持静态路由、参数路由和通配符路由。

---

## 路由

### 基本路由

支持所有标准 HTTP 方法：

```go
app := gona.New()

// GET 请求
app.GET("/users", func(c *gona.Context) {
    c.JSON(200, map[string]string{"message": "Get users"})
})

// POST 请求
app.POST("/users", func(c *gona.Context) {
    c.JSON(201, map[string]string{"message": "Create user"})
})

// PUT 请求
app.PUT("/users/:id", func(c *gona.Context) {
    c.JSON(200, map[string]string{"message": "Update user"})
})

// DELETE 请求
app.DELETE("/users/:id", func(c *gona.Context) {
    c.JSON(200, map[string]string{"message": "Delete user"})
})

// PATCH 请求
app.PATCH("/users/:id", func(c *gona.Context) {
    c.JSON(200, map[string]string{"message": "Patch user"})
})
```

### 路径参数

使用 `:param` 语法定义路径参数：

```go
app.GET("/users/:id", func(c *gona.Context) {
    id := c.Param("id")
    c.JSON(200, map[string]string{
        "user_id": id,
    })
})

app.GET("/posts/:postId/comments/:commentId", func(c *gona.Context) {
    postId := c.Param("postId")
    commentId := c.Param("commentId")
    c.JSON(200, map[string]string{
        "post_id":    postId,
        "comment_id": commentId,
    })
})
```

### 通配符路由

使用 `*param` 语法匹配剩余所有路径：

```go
app.GET("/files/*filepath", func(c *gona.Context) {
    filepath := c.Param("filepath")
    c.String(200, "File path: %s", filepath)
})
// 匹配: /files/a/b/c -> filepath = "a/b/c"
```

### 路由分组

路由分组允许为多个路由设置共同的前缀和中间件：

```go
app := gona.New()

// 创建 API v1 分组
v1 := app.Group("/api/v1")
{
    v1.GET("/users", func(c *gona.Context) {
        c.JSON(200, map[string]string{"version": "v1"})
    })
    
    v1.POST("/users", func(c *gona.Context) {
        c.JSON(201, map[string]string{"version": "v1"})
    })
}

// 创建 API v2 分组
v2 := app.Group("/api/v2")
{
    v2.GET("/users", func(c *gona.Context) {
        c.JSON(200, map[string]string{"version": "v2"})
    })
}
```

#### 嵌套分组

```go
api := app.Group("/api")
{
    v1 := api.Group("/v1")
    {
        users := v1.Group("/users")
        {
            users.GET("/", listUsers)
            users.POST("/", createUser)
            users.GET("/:id", getUser)
        }
    }
}
```

#### 分组中间件

```go
// 为分组添加中间件
admin := app.Group("/admin", gona.BasicAuth(func(u, p string) bool {
    return u == "admin" && p == "secret"
}))
{
    admin.GET("/dashboard", func(c *gona.Context) {
        c.String(200, "Admin Dashboard")
    })
}

// 或使用 Use 方法
api := app.Group("/api")
api.Use(gona.Logger())
{
    api.GET("/users", listUsers)
}
```

---

## 中间件

### 全局中间件

使用 `Use` 方法添加全局中间件，作用于所有路由：

```go
app := gona.New()

// 添加日志和恢复中间件
app.Use(gona.Logger(), gona.Recovery())

app.GET("/hello", func(c *gona.Context) {
    c.String(200, "Hello")
})
```

### 分组中间件

为特定路由分组添加中间件：

```go
api := app.Group("/api", gona.CORS())
{
    api.GET("/users", listUsers)
    api.POST("/users", createUser)
}
```

### 内置中间件

Gona 提供了多个实用的内置中间件：

#### Logger - 请求日志

记录请求方法、路径、耗时和状态码：

```go
app.Use(gona.Logger())
// 输出: [Gona] 200 |    1.234ms | GET /api/users
```

#### Recovery - Panic 恢复

捕获 panic 并返回 500 错误：

```go
app.Use(gona.Recovery())
```

#### RequestID - 请求 ID

为每个请求生成唯一 ID（UUID v4）：

```go
app.Use(gona.RequestID())
// 响应头包含: X-Request-ID: xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx
```

#### CORS - 跨域支持

允许跨域请求：

```go
// 允许所有来源
app.Use(gona.CORS())

// 指定允许的源
app.Use(gona.CORS("https://example.com", "https://app.example.com"))
```

#### BasicAuth - 基础认证

HTTP Basic Authentication：

```go
auth := gona.BasicAuth(func(username, password string) bool {
    return username == "admin" && password == "secret"
})

app.Use(auth)
// 或用于特定分组
admin := app.Group("/admin", auth)
```

### 自定义中间件

中间件是一个函数，接收 `HandlerFunc` 并返回新的 `HandlerFunc`：

```go
// 简单的计时中间件
func TimingMiddleware() gona.MiddlewareFunc {
    return func(next gona.HandlerFunc) gona.HandlerFunc {
        return func(c *gona.Context) {
            start := time.Now()
            
            // 执行后续处理
            next(c)
            
            // 记录耗时
            duration := time.Since(start)
            log.Printf("Request took: %v", duration)
        }
    }
}

// 使用自定义中间件
app.Use(TimingMiddleware())
```

#### 中间件执行顺序

中间件按照洋葱模型执行，先添加的中间件在外层：

```go
app.Use(Middleware1(), Middleware2(), Middleware3())

// 执行顺序:
// Middleware1 (before) -> Middleware2 (before) -> Middleware3 (before)
// -> Handler
// <- Middleware3 (after) <- Middleware2 (after) <- Middleware1 (after)
```

---

## 请求处理

### JSON 绑定

将 JSON 请求体解析到结构体：

```go
type User struct {
    Name  string `json:"name"`
    Email string `json:"email"`
    Age   int    `json:"age"`
}

app.POST("/users", func(c *gona.Context) {
    var user User
    if err := c.BindJSON(&user); err != nil {
        c.AbortWithError(400, "Invalid JSON")
        return
    }
    
    c.JSON(201, user)
})
```

#### 限制请求体大小

```go
app.POST("/upload", func(c *gona.Context) {
    var data MyData
    // 限制为 5MB
    if err := c.BindJSONWithLimit(&data, 5<<20); err != nil {
        c.AbortWithError(413, "Request too large")
        return
    }
    // 处理数据...
})
```

### 查询参数绑定

将 URL 查询参数绑定到结构体：

```go
type UserQuery struct {
    Page     int    `query:"page"`
    PageSize int    `query:"page_size"`
    Sort     string `query:"sort"`
    Name     string `query:"name"`
}

app.GET("/users", func(c *gona.Context) {
    var query UserQuery
    if err := c.BindQuery(&query); err != nil {
        c.AbortWithError(400, "Invalid query parameters")
        return
    }
    
    // 使用默认值
    if query.Page == 0 {
        query.Page = 1
    }
    if query.PageSize == 0 {
        query.PageSize = 10
    }
    
    c.JSON(200, query)
})
// 访问: /users?page=2&page_size=20&sort=name&name=john
```

支持的类型：
- `string`
- `int`, `int8`, `int16`, `int32`, `int64`
- `uint`, `uint8`, `uint16`, `uint32`, `uint64`
- `float32`, `float64`
- `bool`

### 路径参数获取

使用 `Param` 方法获取路径参数：

```go
app.GET("/users/:id/posts/:postId", func(c *gona.Context) {
    userId := c.Param("id")
    postId := c.Param("postId")
    
    c.JSON(200, map[string]string{
        "user_id": userId,
        "post_id": postId,
    })
})
```

---

## 响应渲染

### JSON 响应

```go
app.GET("/users/:id", func(c *gona.Context) {
    user := map[string]interface{}{
        "id":    1,
        "name":  "John Doe",
        "email": "john@example.com",
    }
    c.JSON(200, user)
})

// 统一响应格式
c.JSON(200, map[string]interface{}{
    "code":    200,
    "message": "success",
    "data":    result,
})
```

### XML 响应

```go
app.GET("/users/:id/xml", func(c *gona.Context) {
    user := struct {
        XMLName xml.Name `xml:"user"`
        ID      int      `xml:"id"`
        Name    string   `xml:"name"`
    }{
        ID:   1,
        Name: "John Doe",
    }
    c.XML(200, user)
})
```

### 文本响应

```go
app.GET("/hello", func(c *gona.Context) {
    c.String(200, "Hello, World!")
})

// 格式化字符串
app.GET("/greet/:name", func(c *gona.Context) {
    name := c.Param("name")
    c.String(200, "Hello, %s! Welcome to Gona.", name)
})
```

### HTML 模板

#### 从文件加载模板

```go
// 在应用启动时加载模板
tmpl, err := gona.NewHTMLRender("templates/index.html", "templates/layout.html")
if err != nil {
    log.Fatal(err)
}

app.GET("/", func(c *gona.Context) {
    data := map[string]interface{}{
        "Title": "Home Page",
        "User":  "John",
    }
    
    render := &gona.HTMLRender{
        Template: tmpl.Template,
        Data:     data,
    }
    c.HTML(200, render)
})
```

#### 从字符串加载模板

```go
app.GET("/dynamic", func(c *gona.Context) {
    tmpl, _ := gona.NewHTMLRenderFromString("hello", "<h1>Hello, {{.Name}}</h1>")
    
    render := &gona.HTMLRender{
        Template: tmpl.Template,
        Data:     map[string]string{"Name": "World"},
    }
    c.HTML(200, render)
})
```

### 文件下载

```go
app.GET("/download", func(c *gona.Context) {
    c.File(200, "/path/to/file.pdf", "document.pdf")
})
```

---

## 错误处理

### HTTP 错误

使用预定义的错误或创建自定义错误：

```go
app.GET("/users/:id", func(c *gona.Context) {
    id := c.Param("id")
    
    // 模拟用户不存在
    if id == "999" {
        c.AbortWithError(404, "User not found")
        return
    }
    
    // 或使用预定义错误
    if id == "0" {
        c.AbortWithStatusJSON(400, gona.ErrBadRequest)
        return
    }
    
    c.JSON(200, map[string]string{"id": id})
})
```

#### 自定义 HTTP 错误

```go
err := gona.NewHTTPError(403, "Access denied", errors.New("permission denied"))
log.Println(err.Error()) // HTTP 403: Access denied - permission denied
```

#### 预定义错误

```go
gona.ErrNotFound         // 404
gona.ErrBadRequest       // 400
gona.ErrUnauthorized     // 401
gona.ErrForbidden        // 403
gona.ErrInternalServer   // 500
gona.ErrMethodNotAllowed // 405
```

### Panic 恢复

使用 `Recovery` 中间件自动捕获 panic：

```go
app.Use(gona.Recovery())

app.GET("/panic", func(c *gona.Context) {
    panic("Something went wrong!")
    // 会被 Recovery 中间件捕获，返回 500 错误
})
```

---

## 完整示例

以下是一个完整的 RESTful API 示例：

```go
package main

import (
    "sync"
    "github.com/wumuhengze/gona"
)

// 内存存储（仅用于演示）
var (
    users = make(map[int]User)
    mu    sync.RWMutex
    nextID = 1
)

type User struct {
    ID    int    `json:"id"`
    Name  string `json:"name"`
    Email string `json:"email"`
}

type CreateUserRequest struct {
    Name  string `json:"name"`
    Email string `json:"email"`
}

func main() {
    app := gona.New()
    
    // 全局中间件
    app.Use(gona.Logger(), gona.Recovery(), gona.CORS())
    
    // API v1 分组
    v1 := app.Group("/api/v1")
    {
        // 用户路由
        users := v1.Group("/users")
        {
            // 获取用户列表
            users.GET("/", func(c *gona.Context) {
                mu.RLock()
                defer mu.RUnlock()
                
                userList := make([]User, 0, len(users))
                for _, u := range users {
                    userList = append(userList, u)
                }
                
                c.JSON(200, map[string]interface{}{
                    "code": 200,
                    "data": userList,
                })
            })
            
            // 获取单个用户
            users.GET("/:id", func(c *gona.Context) {
                id := c.Param("id")
                userID := 0
                fmt.Sscanf(id, "%d", &userID)
                
                mu.RLock()
                user, exists := users[userID]
                mu.RUnlock()
                
                if !exists {
                    c.AbortWithError(404, "User not found")
                    return
                }
                
                c.JSON(200, map[string]interface{}{
                    "code": 200,
                    "data": user,
                })
            })
            
            // 创建用户
            users.POST("/", func(c *gona.Context) {
                var req CreateUserRequest
                if err := c.BindJSON(&req); err != nil {
                    c.AbortWithError(400, "Invalid request body")
                    return
                }
                
                if req.Name == "" || req.Email == "" {
                    c.AbortWithError(400, "Name and email are required")
                    return
                }
                
                mu.Lock()
                user := User{
                    ID:    nextID,
                    Name:  req.Name,
                    Email: req.Email,
                }
                users[nextID] = user
                nextID++
                mu.Unlock()
                
                c.JSON(201, map[string]interface{}{
                    "code":    201,
                    "message": "User created",
                    "data":    user,
                })
            })
            
            // 更新用户
            users.PUT("/:id", func(c *gona.Context) {
                id := c.Param("id")
                userID := 0
                fmt.Sscanf(id, "%d", &userID)
                
                var req CreateUserRequest
                if err := c.BindJSON(&req); err != nil {
                    c.AbortWithError(400, "Invalid request body")
                    return
                }
                
                mu.Lock()
                user, exists := users[userID]
                if !exists {
                    mu.Unlock()
                    c.AbortWithError(404, "User not found")
                    return
                }
                
                if req.Name != "" {
                    user.Name = req.Name
                }
                if req.Email != "" {
                    user.Email = req.Email
                }
                users[userID] = user
                mu.Unlock()
                
                c.JSON(200, map[string]interface{}{
                    "code":    200,
                    "message": "User updated",
                    "data":    user,
                })
            })
            
            // 删除用户
            users.DELETE("/:id", func(c *gona.Context) {
                id := c.Param("id")
                userID := 0
                fmt.Sscanf(id, "%d", &userID)
                
                mu.Lock()
                _, exists := users[userID]
                if !exists {
                    mu.Unlock()
                    c.AbortWithError(404, "User not found")
                    return
                }
                delete(users, userID)
                mu.Unlock()
                
                c.JSON(200, map[string]interface{}{
                    "code":    200,
                    "message": "User deleted",
                })
            })
        }
    }
    
    // 健康检查
    app.GET("/health", func(c *gona.Context) {
        c.JSON(200, map[string]string{
            "status": "ok",
        })
    })
    
    // 启动服务
    println("Server starting on :8080")
    app.Run(":8080")
}
```

---

## API 参考

### Engine 方法

| 方法 | 说明 |
|------|------|
| `New()` | 创建新的 Engine 实例 |
| `GET/POST/PUT/DELETE/PATCH/OPTIONS/HEAD(path, handler)` | 注册路由 |
| `Group(prefix, middlewares...)` | 创建路由分组 |
| `Use(middlewares...)` | 添加全局中间件 |
| `Run(addr)` | 启动 HTTP 服务器 |

### Context 方法

| 方法 | 说明 |
|------|------|
| `Param(key)` | 获取路径参数 |
| `BindJSON(obj)` | 绑定 JSON 请求体 |
| `BindJSONWithLimit(obj, maxBytes)` | 绑定 JSON 并限制大小 |
| `BindQuery(obj)` | 绑定查询参数 |
| `JSON(code, data)` | 返回 JSON 响应 |
| `XML(code, data)` | 返回 XML 响应 |
| `String(code, format, values...)` | 返回文本响应 |
| `HTML(code, render)` | 返回 HTML 响应 |
| `File(code, filePath, filename)` | 返回文件下载 |
| `Status(code)` | 设置状态码 |
| `AbortWithError(code, message)` | 中止并返回错误 |
| `AbortWithStatusJSON(code, data)` | 中止并返回 JSON |
| `AbortWithStatus(code)` | 中止并设置状态码 |
| `IsAborted()` | 检查是否已中止 |

### 内置中间件

| 中间件 | 说明 |
|--------|------|
| `Logger()` | 请求日志 |
| `Recovery()` | Panic 恢复 |
| `RequestID()` | 请求 ID |
| `CORS(allowedOrigins...)` | 跨域支持 |
| `BasicAuth(authFunc)` | 基础认证 |

---

## 许可证

MIT License

---

## 贡献

欢迎提交 Issue 和 Pull Request！

---

**注意**: Gona 是一个零依赖的轻量级框架，仅使用 Go 标准库。
