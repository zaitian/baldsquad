---
title: 课程介绍与学习目标
summary: 了解 Gin 框架的特点与最小服务示例，明确本课程学习目标与知识路线。
quiz:
  - question: "Gin 是基于哪个语言生态的 Web 框架？"
    options:
      - "Go"
      - "Python"
      - "Ruby"
    answer: 0
    explanation: "Gin 是 Go 语言中非常流行的轻量高性能 Web 框架，基于 net/http 封装。"
  - question: "在 Gin 中创建一个默认路由引擎通常使用哪个函数？"
    options:
      - "gin.Default()"
      - "gin.NewApp()"
      - "gin.Create()"
    answer: 0
    explanation: "`gin.Default()` 返回带有日志与恢复中间件的引擎；`gin.New()` 返回不带默认中间件的空引擎。"
---

Gin 是 Go 语言生态中最受欢迎的 Web 框架之一，以简洁的 API、出色的性能和丰富的中间件生态著称。本课程将带你从第一个接口开始，逐步完成一个结构清晰的后端项目。

## 课程简介

课程围绕真实的 API 服务展开：路由与参数绑定、中间件与统一响应、GORM 数据持久化、项目分层与部署配置。学完后你可以独立开发常见的增删改查接口与鉴权接口。

## 学习目标

完成本课程后，你将能够：

- 使用 Gin 创建 HTTP 服务并规划路由分组
- 正确绑定路径参数、查询参数与 JSON 请求体
- 编写日志、鉴权、跨域等中间件并理解执行顺序
- 使用 GORM 完成模型定义、自动迁移与常用 CRUD
- 组织 handler / service / repository 分层并完成容器化部署

## 初始化项目

```bash
mkdir demo-api && cd demo-api
go mod init demo-api
go get github.com/gin-gonic/gin
```

## 最小服务示例

```go
package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "pong"})
	})
	if err := r.Run(":8080"); err != nil {
		panic(err)
	}
}
```

启动后访问 `http://localhost:8080/ping`，即可看到返回的 JSON：

```bash
curl http://localhost:8080/ping
# {"message":"pong"}
```

> 小提示：示例代码需要拉取依赖，建议在本地 Go 环境中运行，并开启 `GOPROXY=https://goproxy.cn,direct` 加速模块下载。
