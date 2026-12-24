---
title: 装饰器与面向对象进阶
summary: 学习闭包与装饰器，掌握类继承、魔术方法、属性管理与 dataclass。
quiz:
  - question: "装饰器在 Python 中的本质是什么？"
    options:
      - "接收函数并返回新函数的高阶函数"
      - "一种特殊的注释"
      - "只能用于类的语法"
    answer: 0
    explanation: "装饰器是被 `@` 语法调用的高阶函数，用来在不修改原函数代码的前提下增强其行为。"
  - question: "哪个魔术方法用于返回对象的“可读字符串表示”，通常在调试时显示？"
    options:
      - "__repr__"
      - "__call__"
      - "__len__"
    answer: 0
    explanation: "`__repr__` 面向开发者、用于日志与调试；`__str__` 面向用户打印显示。"
---

## 闭包

```python run
def make_counter(start=0):
    count = start

    def inc(step=1):
        nonlocal count
        count += step
        return count

    return inc

counter = make_counter(10)
print(counter(), counter(), counter(5))
```

## 装饰器

```python run
import functools
import time

def timed(func):
    @functools.wraps(func)
    def wrapper(*args, **kwargs):
        start = time.perf_counter()
        result = func(*args, **kwargs)
        cost = (time.perf_counter() - start) * 1000
        print(f"{func.__name__} 耗时 {cost:.2f} ms")
        return result
    return wrapper

@timed
def slow_sum(n):
    return sum(range(n))

print("结果:", slow_sum(1_000_000))
```

使用 `functools.wraps` 保留原函数的 `__name__`、`__doc__` 等元信息。带参数的装饰器可以再包一层函数实现。

## 类与继承

```python run
class Animal:
    def __init__(self, name):
        self.name = name

    def speak(self):
        return f"{self.name} 发出声音"

class Dog(Animal):
    def speak(self):
        return f"{self.name} 汪汪叫"

class Cat(Animal):
    def speak(self):
        return f"{self.name} 喵喵叫"

for animal in [Dog("旺财"), Cat("咪咪")]:
    print(animal.speak())
```

## 魔术方法

```python run
class Cart:
    def __init__(self):
        self.items = []

    def add(self, name, price):
        self.items.append((name, price))

    def __len__(self):
        return len(self.items)

    def __getitem__(self, index):
        return self.items[index]

    def __repr__(self):
        return f"Cart(items={len(self)})"

cart = Cart()
cart.add("键盘", 199)
cart.add("鼠标", 89)
print(len(cart), cart[0], repr(cart))
```

## dataclass

```python run
from dataclasses import dataclass, field

@dataclass
class User:
    username: str
    age: int = 18
    tags: list[str] = field(default_factory=list)

    def is_adult(self) -> bool:
        return self.age >= 18

u = User("小蓝", tags=["python"])
print(u, u.is_adult())
```

> 小提示：优先使用组合与 dataclass 表达数据，继承层级保持在两层左右更易维护。
