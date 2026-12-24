---
title: Go 语言简介与环境搭建
summary: 了解 Go 语言的特点、应用场景，并编写第一个 Go 程序。
quiz:
  - question: Go 程序的入口函数是什么？
    options:
      - start()
      - main()
      - init()
    answer: 1
    explanation: Go 程序的入口是 main 包中的 main() 函数。
---

Go（又称 Golang）是 Google 开发的一门静态强类型、编译型语言，以简洁、高效、并发友好著称。

## Go 的特点

- **语法简洁**：关键字少，学习成本低。
- **编译速度快**：生成单一可执行文件，部署方便。
- **原生并发**：通过 goroutine 和 channel 轻松编写并发程序。
- **标准库强大**：内置 HTTP 服务、JSON、文件处理等能力。

## 应用场景

Go 广泛应用于云原生基础设施（Docker、Kubernetes）、微服务、API 服务、CLI 工具和网络编程。

## 安装 Go

从官网下载对应系统的安装包并安装，然后在终端执行：

```bash
go version
```

看到版本信息说明安装成功。

## 第一个 Go 程序

新建一个 `main.go` 文件：

```go run
package main

import "fmt"

func main() {
	fmt.Println("Hello, BaldSquad!")
	fmt.Println("欢迎学习 Go 语言")
}
```

运行代码：

```bash
go run main.go
```

> 小提示：Go 使用 gofmt 统一代码格式，保存文件时大多数编辑器会自动格式化。
