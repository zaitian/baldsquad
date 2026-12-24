---
title: 变量与数据类型
summary: 学习 Python 变量的使用，以及数字、字符串、列表、字典、布尔值等数据类型。
quiz:
  - question: type(3.14) 的结果是什么？
    options:
      - int
      - float
      - str
    answer: 1
    explanation: 3.14 是浮点数，类型为 float。
---

Python 是动态类型语言，定义变量时不需要声明类型，直接赋值即可。

## 变量与赋值

```python run
name = "小明"
age = 18
height = 1.75
is_student = True

print(name, age, height, is_student)
print(type(age), type(height), type(name))
```

## 字符串

字符串使用单引号或双引号包裹，支持 f-string 格式化：

```python run
first = "Hello"
second = "Python"
print(first + ", " + second + "!")
print(f"{first}, {second}!")

text = "BaldSquad"
print("长度：", len(text))
print("大写：", text.upper())
```

## 列表与字典

- 列表（list）：有序集合，可增删元素。
- 字典（dict）：键值对集合，通过键快速查找值。

```python run
fruits = ["苹果", "香蕉", "橙子"]
fruits.append("葡萄")
print(fruits)
print(fruits[0], fruits[-1])

user = {"name": "小红", "age": 20, "city": "北京"}
print(user["name"])
user["age"] = 21
print(user)
```

## 类型转换

```python run
print(int("42") + 8)
print(str(100) + "分")
print(float("3.5") * 2)
```

> 提示：可以用 `type(value)` 随时查看变量的类型，排查问题非常有用。
