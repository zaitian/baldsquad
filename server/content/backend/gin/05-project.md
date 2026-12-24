---
title: 项目分层、错误处理与部署
summary: 组织 handler、service、repository 分层结构，统一错误处理，并完成配置管理与 Docker 部署。
quiz:
  - question: "为什么推荐把数据库访问封装在 repository 层？"
    options:
      - "隔离业务逻辑与数据访问细节，便于测试和替换存储实现"
      - "减少 Go 文件数量"
      - "让 SQL 执行更快"
    answer: 0
    explanation: "分层能让业务代码不直接依赖 GORM，单元测试时可以轻松 mock，也更方便后续更换数据库。"
  - question: "优雅关闭 HTTP 服务通常使用标准库的哪个方法？"
    options:
      - "http.Server.Shutdown(ctx)"
      - "http.Server.Close()"
      - "gin.Engine.Run()"
    answer: 0
    explanation: "`Shutdown` 会等待正在处理的请求完成后再关闭服务，避免强制断开连接。"
---

小项目把所有逻辑写在 `main.go` 里没问题，但功能一多就需要清晰的分层结构。

## 目录结构参考

```
demo-api/
├─ main.go              # 入口：配置、数据库、路由、优雅关闭
├─ internal/
│  ├─ config/           # 环境变量配置
│  ├─ models/           # GORM 模型
│  ├─ repository/       # 数据访问层
│  ├─ service/          # 业务逻辑层
│  ├─ handlers/         # HTTP 处理与参数绑定
│  └─ middleware/       # 中间件
├─ go.mod
└─ Dockerfile
```

## 分层调用关系

```go
// repository/course.go
type CourseRepository struct{ db *gorm.DB }

func (r *CourseRepository) FindBySlug(slug string) (*models.Course, error) {
	var course models.Course
	if err := r.db.Where("slug = ?", slug).First(&course).Error; err != nil {
		return nil, err
	}
	return &course, nil
}
```

```go
// service/course.go
type ErrNotFound struct{ Resource string }

func (e ErrNotFound) Error() string { return e.Resource + "不存在" }

type CourseService struct{ repo *repository.CourseRepository }

func (s *CourseService) Detail(slug string) (*models.Course, error) {
	course, err := s.repo.FindBySlug(slug)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound{Resource: "课程"}
	}
	return course, err
}
```

## 统一错误处理

```go
func writeError(c *gin.Context, err error) {
	var notFound service.ErrNotFound
	switch {
	case errors.As(err, &notFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, service.ErrForbidden):
		c.JSON(http.StatusForbidden, gin.H{"error": "没有权限"})
	default:
		log.Printf("internal error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "服务暂时不可用"})
	}
}
```

## 优雅关闭

```go
srv := &http.Server{Addr: ":" + cfg.Port, Handler: r}

go func() {
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("listen failed: %v", err)
	}
}()

quit := make(chan os.Signal, 1)
signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
<-quit

ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()
_ = srv.Shutdown(ctx)
```

## Dockerfile 示例

```dockerfile
FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /out/api .

FROM alpine:3.20
WORKDIR /app
COPY --from=build /out/api /app/api
EXPOSE 8080
USER 65534
ENTRYPOINT ["/app/api"]
```

> 恭喜你完成 Go Web 开发（Gin）课程！建议动手实现一个带鉴权与分页的小项目巩固所学。
