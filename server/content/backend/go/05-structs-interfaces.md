---
title: 结构体与接口
summary: 了解 Go 的结构体、方法以及接口抽象，理解隐式接口实现。
quiz:
  - question: Go 中结构体如何定义？
    options:
      - class User {}
      - type User struct {}
      - struct User {}
    answer: 1
    explanation: Go 使用 type 名称 struct {} 的方式定义结构体。
---

Go 不是面向对象语言，但它通过结构体（struct）和方法提供面向对象的组织方式，并通过接口（interface）实现抽象和多态。

## 定义结构体

```go run
package main

import "fmt"

type User struct {
	Name string
	Age  int
}

func main() {
	u := User{Name: "小明", Age: 18}
	fmt.Printf("%+v\n", u)
	fmt.Println(u.Name, u.Age)
}
```

## 方法

方法是为某个类型定义的函数，通过接收者关联：

```go run
package main

import "fmt"

type User struct {
	Name string
	Age  int
}

func (u User) Introduce() string {
	return fmt.Sprintf("我是 %s，今年 %d 岁", u.Name, u.Age)
}

func main() {
	u := User{Name: "小红", Age: 20}
	fmt.Println(u.Introduce())
}
```

## 接口

接口定义行为集合。Go 的接口是隐式实现的：只要类型实现了接口中的所有方法，就自动满足该接口。

```go run
package main

import "fmt"

type Speaker interface {
	Speak() string
}

type Dog struct{ Name string }
type Cat struct{ Name string }

func (d Dog) Speak() string { return d.Name + "：汪汪" }
func (c Cat) Speak() string { return c.Name + "：喵喵" }

func main() {
	speakers := []Speaker{Dog{Name: "旺财"}, Cat{Name: "咪咪"}}
	for _, s := range speakers {
		fmt.Println(s.Speak())
	}
}
```

> 恭喜你完成了 Go 语言入门教程！继续探索 goroutine、channel 与标准库，你会发现 Go 的更多魅力。
