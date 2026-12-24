---
title: 课程介绍与学习目标
summary: 明确进阶学习路线，回顾虚拟环境与模块，了解迭代器与可迭代对象的基本概念。
quiz:
  - question: "Python 中创建虚拟环境的常用命令是？"
    options:
      - "python -m venv .venv"
      - "python install env"
      - "pip new env .venv"
    answer: 0
    explanation: "`python -m venv .venv` 会在当前目录创建名为 .venv 的独立虚拟环境。"
  - question: "下列哪一项是“可迭代对象”的必备条件？"
    options:
      - "能通过 iter() 获得迭代器"
      - "必须是列表"
      - "必须有 len() 方法"
    answer: 0
    explanation: "实现了 `__iter__` 方法（或支持序列协议）的对象都是可迭代对象，可被 for 循环遍历。"
---

本课程适合已经掌握 Python 基础语法（变量、条件、循环、函数、列表与字典）的学习者，重点讲解写出“地道、可维护 Python 代码”的关键能力。

## 课程简介

课程内容覆盖：推导式与生成器、装饰器与面向对象进阶、asyncio 异步编程，以及虚拟环境、测试、日志、类型注解等工程化实践。每章都配有可在线运行的示例。

## 学习目标

完成本课程后，你将能够：

- 使用推导式与生成器写出简洁高效的数据处理代码
- 理解闭包、装饰器并编写可复用的函数增强逻辑
- 掌握继承、魔术方法与数据类等面向对象进阶用法
- 使用 asyncio 编写并发 IO 程序
- 用 venv、pytest、logging 与类型注解规范项目开发

## 环境准备

```bash
python -m venv .venv
# Windows
.venv\Scripts\activate
# macOS / Linux
source .venv/bin/activate

pip install -r requirements.txt
```

## 回顾：模块与包

```python run
import math
from datetime import date

print("圆周率约等于", round(math.pi, 4))
print("今天日期", date.today().isoformat())
```

> 小提示：所有进阶特性都建立在可读性之上，先让代码清晰，再追求技巧。
