---
title: 条件与循环
summary: 学习 Go 的 if 条件语句、switch 分支以及 for 循环的常见写法。
quiz:
  - question: Go 中实现循环使用哪个关键字？
    options:
      - while
      - for
      - loop
    answer: 1
    explanation: Go 只提供 for 关键字来实现各种循环。
---

Go 的流程控制语句简洁直观，条件表达式不需要用括号包裹。

## if 条件语句

```go run
package main

import "fmt"

func main() {
	score := 85
	if score >= 90 {
		fmt.Println("优秀")
	} else if score >= 60 {
		fmt.Println("及格")
	} else {
		fmt.Println("需要努力")
	}
}
```

Go 的 `if` 还支持初始化语句，常用于错误判断：

```go run
package main

import "fmt"

func main() {
	if n := 10; n > 5 {
		fmt.Println("n 大于 5，值为", n)
	}
}
```

## switch 语句

Go 的 `switch` 每个分支默认自动 `break`，不需要手动写：

```go run
package main

import "fmt"

func main() {
	day := "monday"
	switch day {
	case "monday", "tuesday":
		fmt.Println("工作日")
	case "saturday", "sunday":
		fmt.Println("周末")
	default:
		fmt.Println("其他日子")
	}
}
```

## for 循环

Go 只有 `for` 一种循环关键字，可以写出多种形式：

```go run
package main

import "fmt"

func main() {
	// 经典形式
	for i := 1; i <= 3; i++ {
		fmt.Println("计数：", i)
	}

	// 类似 while
	sum := 0
	n := 5
	for n > 0 {
		sum += n
		n--
	}
	fmt.Println("1 到 5 的和：", sum)

	// 遍历切片
	fruits := []string{"苹果", "香蕉", "橙子"}
	for index, fruit := range fruits {
		fmt.Printf("%d: %s\n", index, fruit)
	}
}
```

> 提示：`switch` 无条件写法常用于替代复杂的 if/else 链，代码更清晰。
