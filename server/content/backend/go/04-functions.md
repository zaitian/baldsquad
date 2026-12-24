---
title: 函数与多返回值
summary: 学习 Go 函数的定义、多返回值、命名返回值以及可变参数。
quiz:
  - question: Go 函数可以返回多个值吗？
    options:
      - 可以
      - 不可以
      - 只有 main 函数可以
    answer: 0
    explanation: Go 函数天然支持多返回值，常用于返回结果和错误信息。
---

函数是 Go 程序的基本组成单元。Go 函数支持多返回值，这是它的一个显著特点。

## 基本函数

```go run
package main

import "fmt"

func greet(name string) string {
	return "你好，" + name
}

func main() {
	fmt.Println(greet("BaldSquad"))
}
```

## 多返回值

```go run
package main

import "fmt"

func calc(a, b int) (int, int) {
	return a + b, a * b
}

func main() {
	sum, product := calc(3, 4)
	fmt.Println("和：", sum)
	fmt.Println("积：", product)
}
```

## 命名返回值

```go run
package main

import "fmt"

func divide(a, b int) (result int, ok bool) {
	if b == 0 {
		return 0, false
	}
	return a / b, true
}

func main() {
	if result, ok := divide(10, 3); ok {
		fmt.Println("结果：", result)
	}
	if _, ok := divide(10, 0); !ok {
		fmt.Println("除数不能为 0")
	}
}
```

## 可变参数

使用 `...` 可以传入任意数量的参数：

```go run
package main

import "fmt"

func sum(numbers ...int) int {
	total := 0
	for _, n := range numbers {
		total += n
	}
	return total
}

func main() {
	fmt.Println(sum(1, 2, 3))
	fmt.Println(sum(10, 20, 30, 40))
}
```

> 提示：Go 中经常用 `(value, err)` 的多返回值风格处理错误，调用方先判断 err 是否为 nil。
