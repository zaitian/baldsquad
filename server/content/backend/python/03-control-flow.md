---
title: 条件与循环
summary: 掌握 Python 的 if 条件语句、for 循环、while 循环以及 break 和 continue。
quiz:
  - question: Python 使用什么符号表示代码块？
    options:
      - 花括号 {}
      - 缩进
      - begin/end
    answer: 1
    explanation: Python 依靠缩进划分代码块，通常为 4 个空格。
---

Python 使用缩进表示代码块，条件与循环语句都以冒号结尾。

## if 条件语句

```python run
score = 85

if score >= 90:
    print("优秀")
elif score >= 60:
    print("及格")
else:
    print("需要努力")
```

## for 循环

`for` 常用于遍历列表、字符串、range 等可迭代对象：

```python run
fruits = ["苹果", "香蕉", "橙子"]
for fruit in fruits:
    print("水果：", fruit)

for i in range(1, 6):
    print("第", i, "次")
```

## while 循环

```python run
count = 3
while count > 0:
    print("倒计时：", count)
    count -= 1
print("开始！")
```

## break 与 continue

- `break`：跳出整个循环。
- `continue`：跳过本次循环，继续下一次。

```python run
for i in range(1, 10):
    if i == 3:
        continue
    if i == 6:
        break
    print("循环值：", i)
```

> 提示：遍历列表时如果需要同时获取下标，可以使用 `enumerate`。
