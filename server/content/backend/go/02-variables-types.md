---
title: 变量、常量与基本类型
summary: 掌握 Go 中变量的声明方式、常量、以及常见的基本数据类型。
quiz:
  - question: Go 中哪个关键字声明常量？
    options:
      - var
      - const
      - let
    answer: 1
    explanation: const 用于声明常量，值在编译期确定且不可修改。
---

Go 是一门静态类型语言，变量在声明时类型就已确定。Go 提供了简洁的变量声明语法。

## 变量声明

```go run
package main

import "fmt"

func main() {
	// 完整写法
	var name string = "BaldSquad"
	// 类型推断
	var age = 3
	// 短变量声明（只能在函数内使用）
	count := 100

	fmt.Println(name, age, count)
}
```

## 常量

使用 `const` 声明常量，常量在编译期确定，不能修改：

```go run
package main

import "fmt"

const AppName = "BaldSquad"

func main() {
	const pi = 3.14
	fmt.Println(AppName, pi)
}
```

## 基本类型

| 类型 | 说明 | 示例 |
| --- | --- | --- |
| `int` | 整数 | `42` |
| `float64` | 浮点数 | `3.14` |
| `string` | 字符串 | `"hello"` |
| `bool` | 布尔值 | `true`、`false` |
| `rune` | 单个 Unicode 字符 | `'中'` |

## 字符串拼接与格式化

```go run
package main

import "fmt"

func main() {
	first := "Hello"
	second := "Go"
	message := first + ", " + second + "!"
	fmt.Println(message)
	fmt.Printf("长度：%d，内容：%s\n", len(message), message)
}
```

> 注意：Go 中未使用的变量会导致编译错误，这是 Go 强制保持代码整洁的设计。
