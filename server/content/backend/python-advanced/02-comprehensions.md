---
title: 推导式、迭代器与生成器
summary: 掌握列表/字典/集合推导式、生成器表达式以及 yield 生成器的惰性求值特性。
quiz:
  - question: "生成器函数与普通函数的关键区别是什么？"
    options:
      - "生成器函数使用 yield，返回可按需产生值的生成器对象"
      - "生成器函数必须返回列表"
      - "生成器函数不能被调用"
    answer: 0
    explanation: "含有 `yield` 的函数就是生成器函数，每次迭代时才计算并产出一个值。"
  - question: "表达式 `[x * 2 for x in range(5) if x % 2 == 0]` 的结果是？"
    options:
      - "[0, 4, 8]"
      - "[0, 2, 4]"
      - "[2, 6, 10]"
    answer: 0
    explanation: "过滤出偶数 0、2、4，再乘以 2 得到 0、4、8。"
---

## 推导式

```python run
squares = [x * x for x in range(1, 6)]
print("列表推导式:", squares)

even_set = {x for x in range(10) if x % 2 == 0}
print("集合推导式:", sorted(even_set))

word_lengths = {word: len(word) for word in ["python", "go", "sql"]}
print("字典推导式:", word_lengths)

pairs = [(i, i * 2) for i in range(3)]
print("元组列表:", pairs)
```

推导式可以让“创建新集合 + 过滤/转换”的代码更紧凑，但嵌套超过两层时建议改回普通循环。

## 生成器表达式

```python run
nums = (x * x for x in range(1000000))
print("前 5 个平方数:", [next(nums) for _ in range(5)])
```

生成器表达式使用圆括号，不会一次性把所有结果放进内存，适合处理大数据集：

```python
total = sum(x * x for x in range(1, 1001))
```

## yield 生成器

```python run
def fibonacci(limit):
    a, b = 0, 1
    while a < limit:
        yield a
        a, b = b, a + b

for n in fibonacci(50):
    print(n, end=" ")
print()
```

生成器在每次迭代时暂停并保存状态，调用方请求下一个值时继续执行，非常适合“流式”数据。

## 迭代器协议

- 可迭代对象实现 `__iter__`，返回迭代器
- 迭代器实现 `__next__`，没有更多元素时抛出 `StopIteration`

```python run
class Countdown:
    def __init__(self, start):
        self.current = start

    def __iter__(self):
        return self

    def __next__(self):
        if self.current <= 0:
            raise StopIteration
        value = self.current
        self.current -= 1
        return value

print(list(Countdown(3)))
```

> 小提示：`itertools` 标准库提供了 `chain`、`islice`、`groupby` 等实用迭代工具。
