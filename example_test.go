package gona

import (
	"net/http/httptest"
	"strings"
	"testing"
)

// TestRouterBasic 测试基本路由功能
func TestRouterBasic(t *testing.T) {
	engine := New()
	engine.GET("/hello", func(c *Context) {
		c.String(200, "Hello, World!")
	})

	// 创建测试请求
	req := httptest.NewRequest("GET", "/hello", nil)
	w := httptest.NewRecorder()

	// 执行请求
	engine.ServeHTTP(w, req)

	// 验证响应
	if w.Code != 200 {
		t.Errorf("Expected status 200, got %d", w.Code)
	}
	if w.Body.String() != "Hello, World!" {
		t.Errorf("Expected 'Hello, World!', got '%s'", w.Body.String())
	}
}

// TestRouterParams 测试参数路由
func TestRouterParams(t *testing.T) {
	engine := New()
	engine.GET("/user/:id", func(c *Context) {
		id := c.Param("id")
		c.String(200, "User ID: "+id)
	})

	req := httptest.NewRequest("GET", "/user/123", nil)
	w := httptest.NewRecorder()

	engine.ServeHTTP(w, req)

	if w.Code != 200 {
		t.Errorf("Expected status 200, got %d", w.Code)
	}
	if w.Body.String() != "User ID: 123" {
		t.Errorf("Expected 'User ID: 123', got '%s'", w.Body.String())
	}
}

// TestRouterGroup 测试路由分组
func TestRouterGroup(t *testing.T) {
	engine := New()

	api := engine.Group("/api")
	v1 := api.Group("/v1")

	v1.GET("/users", func(c *Context) {
		c.String(200, "Users list")
	})

	req := httptest.NewRequest("GET", "/api/v1/users", nil)
	w := httptest.NewRecorder()

	engine.ServeHTTP(w, req)

	if w.Code != 200 {
		t.Errorf("Expected status 200, got %d", w.Code)
	}
	if w.Body.String() != "Users list" {
		t.Errorf("Expected 'Users list', got '%s'", w.Body.String())
	}
}

// TestMiddleware 测试中间件
func TestMiddleware(t *testing.T) {
	engine := New()

	executionOrder := []string{}

	// 添加全局中间件
	engine.Use(func(next HandlerFunc) HandlerFunc {
		return func(c *Context) {
			executionOrder = append(executionOrder, "middleware1-before")
			next(c)
			executionOrder = append(executionOrder, "middleware1-after")
		}
	})

	engine.GET("/test", func(c *Context) {
		executionOrder = append(executionOrder, "handler")
		c.String(200, "OK")
	})

	req := httptest.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()

	engine.ServeHTTP(w, req)

	// 验证执行顺序
	expected := []string{"middleware1-before", "handler", "middleware1-after"}
	if len(executionOrder) != len(expected) {
		t.Errorf("Expected %d steps, got %d", len(expected), len(executionOrder))
	}
	for i, step := range expected {
		if executionOrder[i] != step {
			t.Errorf("Step %d: expected '%s', got '%s'", i, step, executionOrder[i])
		}
	}
}

// TestNotFound 测试404处理
func TestNotFound(t *testing.T) {
	engine := New()
	engine.GET("/exists", func(c *Context) {
		c.String(200, "OK")
	})

	req := httptest.NewRequest("GET", "/not-exists", nil)
	w := httptest.NewRecorder()

	engine.ServeHTTP(w, req)

	if w.Code != 404 {
		t.Errorf("Expected status 404, got %d", w.Code)
	}
}

// TestBindJSON 测试JSON绑定
func TestBindJSON(t *testing.T) {
	engine := New()

	type User struct {
		Name string `json:"name"`
		Age  int    `json:"age"`
	}

	var capturedUser User

	engine.POST("/user", func(c *Context) {
		err := c.BindJSON(&capturedUser)
		if err != nil {
			c.String(400, "Bad request")
			return
		}
		c.String(200, "OK")
	})

	// 创建带 JSON 数据的请求
	jsonBody := `{"name":"Alice","age":30}`
	req := httptest.NewRequest("POST", "/user", strings.NewReader(jsonBody))
	w := httptest.NewRecorder()

	engine.ServeHTTP(w, req)

	if w.Code != 200 {
		t.Errorf("Expected status 200, got %d", w.Code)
	}
	if capturedUser.Name != "Alice" {
		t.Errorf("Expected name 'Alice', got '%s'", capturedUser.Name)
	}
	if capturedUser.Age != 30 {
		t.Errorf("Expected age 30, got %d", capturedUser.Age)
	}
}

// TestCORS 测试CORS中间件
func TestCORS(t *testing.T) {
	engine := New()
	engine.Use(CORS("https://example.com"))

	// 注册所有方法的route
	engine.GET("/test", func(c *Context) {
		c.String(200, "OK")
	})
	engine.OPTIONS("/test", func(c *Context) {
		c.String(204, "")
	})

	// 测试预检请求
	req := httptest.NewRequest("OPTIONS", "/test", nil)
	req.Header.Set("Origin", "https://example.com")
	w := httptest.NewRecorder()

	engine.ServeHTTP(w, req)

	if w.Code != 204 {
		t.Errorf("Expected status 204 for OPTIONS, got %d", w.Code)
	}
	if w.Header().Get("Access-Control-Allow-Origin") != "https://example.com" {
		t.Errorf("Expected CORS header 'https://example.com', got '%s'", w.Header().Get("Access-Control-Allow-Origin"))
	}
}

// TestRecovery 测试Recovery中间件
func TestRecovery(t *testing.T) {
	engine := New()
	engine.Use(Recovery())

	engine.GET("/panic", func(c *Context) {
		panic("test panic")
	})

	req := httptest.NewRequest("GET", "/panic", nil)
	w := httptest.NewRecorder()

	// 不应该panic
	engine.ServeHTTP(w, req)

	if w.Code != 500 {
		t.Errorf("Expected status 500 after panic recovery, got %d", w.Code)
	}
}
