---
title: 函数与模块
summary: 学习 Python 函数的定义、参数、返回值，以及模块的导入与使用。
quiz:
  - question: Python 中定义函数使用哪个关键字？
    options:
      - func
      - def
      - function
    answer: 1
    explanation: Python 使用 def 关键字定义函数。
---

函数把一段可复用的逻辑封装起来。Python 使用 `def` 定义函数。

## 定义函数

```python run
def greet(name):
    return f"你好，{name}！"

print(greet("BaldSquad"))
print(greet("小明"))
```

## 默认参数与关键字参数

```python run
def introduce(name, age=18, city="北京"):
    return f"{name} 今年 {age} 岁，来自 {city}"

print(introduce("小红"))
print(introduce("小刚", city="上海"))
```

## 多返回值

```python run
def calc(a, b):
    return a + b, a * b, a - b

sum_value, product, diff = calc(6, 2)
print(sum_value, product, diff)
```

## 常用内置函数与模块

```python run
import math

numbers = [5, 2, 9, 1, 7]
print("最大值：", max(numbers))
print("排序：", sorted(numbers))
print("平方根：", math.sqrt(16))
```

## 综合示例

```python run
def average(scores):
    return round(sum(scores) / len(scores), 2)

scores = [90, 85, 77, 92]
print("平均分：", average(scores))
```

> 恭喜你完成了 Python 入门教程！继续学习文件操作、异常处理与常用库，就能写出更实用的程序。
