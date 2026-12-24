---
title: 路由与参数绑定
summary: 学习路由方法、路由分组、路径参数、查询参数以及 JSON 请求体绑定与校验。
quiz:
  - question: "获取路径 `/users/:id` 中的 id 参数，在 Gin 中应使用哪个方法？"
    options:
      - "c.Param(\"id\")"
      - "c.Query(\"id\")"
      - "c.PostForm(\"id\")"
    answer: 0
    explanation: "`c.Param` 读取路径参数，`c.Query` 读取 URL 查询参数，`c.PostForm` 读取表单字段。"
  - question: "使用 `ShouldBindJSON` 绑定请求体时，如果 JSON 缺少必填字段（binding:\"required\"），会发生什么？"
    options:
      - "返回绑定错误，需要自行判断并返回 400"
      - "自动跳过该请求"
      - "自动补全默认值"
    answer: 0
    explanation: "ShouldBindJSON 会把校验错误作为 error 返回，开发者应检查 err 并返回 400 响应。"
---

## 基本路由

```go
r := gin.Default()

r.GET("/courses", listCourses)
r.GET("/courses/:slug", getCourse)
r.POST("/courses", createCourse)
r.PUT("/courses/:id", updateCourse)
r.DELETE("/courses/:id", deleteCourse)
```

Gin 支持 `GET`、`POST`、`PUT`、`PATCH`、`DELETE`、`OPTIONS`、`HEAD` 等常见方法，也支持 `Any` / `Handle` 灵活注册。

## 路由分组

```go
api := r.Group("/api")
{
	api.GET("/health", health)

	admin := api.Group("/admin")
	admin.Use(authMiddleware(), adminOnly())
	{
		admin.GET("/stats", adminStats)
		admin.POST("/courses", createCourse)
	}
}
```

分组可以把同一前缀、同一批中间件的路由组织在一起，避免重复代码。

## 参数绑定

```go
type CreateCourseRequest struct {
	Title    string `json:"title" binding:"required"`
	Slug     string `json:"slug" binding:"required,min=3,max=60"`
	Category uint   `json:"category_id" binding:"required"`
	Level    string `json:"level" binding:"oneof=beginner intermediate advanced"`
}

func createCourse(c *gin.Context) {
	var req CreateCourseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数不正确"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"course": req})
}
```

## 查询参数与分页

```go
func listCourses(c *gin.Context) {
	page := c.DefaultQuery("page", "1")
	pageSize := c.DefaultQuery("page_size", "20")
	keyword := c.Query("keyword") // 不存在时为空字符串

	c.JSON(http.StatusOK, gin.H{
		"page":      page,
		"page_size": pageSize,
		"keyword":   keyword,
	})
}
```

## 响应格式约定

```go
// 成功
c.JSON(http.StatusOK, gin.H{"data": item})
// 创建成功
c.JSON(http.StatusCreated, gin.H{"data": created})
// 参数错误
c.JSON(http.StatusBadRequest, gin.H{"error": "参数不正确"})
// 未登录
c.JSON(http.StatusUnauthorized, gin.H{"error": "请先登录"})
```

> 小提示：统一响应结构与状态码约定，能显著降低前后端联调成本。
