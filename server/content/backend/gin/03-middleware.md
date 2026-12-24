---
title: 中间件与统一响应
summary: 理解 Gin 中间件的执行链路，编写日志、鉴权与跨域中间件，并封装统一响应工具函数。
quiz:
  - question: "在 Gin 中间件中，调用 `c.Next()` 的作用是什么？"
    options:
      - "继续执行后续处理函数，执行完后再回到当前中间件"
      - "立即终止请求"
      - "注册新的路由"
    answer: 0
    explanation: "`c.Next()` 进入后续处理链，返回后当前中间件仍可执行收尾逻辑（例如记录耗时）。"
  - question: "想中止后续处理并返回 401，应该使用哪个方法？"
    options:
      - "c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{\"error\": \"请先登录\"})"
      - "c.Next()"
      - "c.JSON(http.StatusOK, nil)"
    answer: 0
    explanation: "`AbortWithStatusJSON` 会阻止后续 handler 执行并直接写入 JSON 响应。"
---

中间件是 Gin 的核心能力之一，常用于日志、鉴权、跨域、限流与错误恢复。

## 执行顺序

```go
r := gin.New()
r.Use(RequestID(), AccessLog(), Recovery())
```

请求会按注册顺序进入中间件，`c.Next()` 之后的部分按相反顺序执行，形如“洋葱模型”。

```go
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.GetHeader("X-Request-ID")
		if id == "" {
			id = "auto-generated-id"
		}
		c.Set("request_id", id)
		c.Header("X-Request-ID", id)
		c.Next()
	}
}

func AccessLog() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		log.Printf("%s %s %d %dms",
			c.Request.Method,
			c.Request.URL.Path,
			c.Writer.Status(),
			time.Since(start).Milliseconds(),
		)
	}
}
```

## 鉴权中间件

```go
func RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("Authorization")
		if token == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "请先登录"})
			return
		}
		user, err := parseToken(token)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "登录已失效"})
			return
		}
		c.Set("user", user)
		c.Next()
	}
}

func currentUser(c *gin.Context) *User {
	v, _ := c.Get("user")
	user, _ := v.(*User)
	return user
}
```

## 跨域中间件

```go
func CORS() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Headers", "Authorization, Content-Type, X-Request-ID")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}
```

## 统一响应工具

```go
func OK(c *gin.Context, data any) {
	c.JSON(http.StatusOK, gin.H{"data": data})
}

func Fail(c *gin.Context, status int, message string) {
	c.JSON(status, gin.H{"error": message})
}
```

> 小提示：生产环境建议把日志输出为 JSON 结构化格式，并透传请求 ID 便于排查问题。
