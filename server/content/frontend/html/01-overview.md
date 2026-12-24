---
title: 课程介绍与学习目标
summary: 了解 HTML 在网页开发中的作用，明确本课程的学习目标与学习路径。
quiz:
  - question: "HTML 的主要作用是什么？"
    options:
      - "描述网页的结构与内容"
      - "负责网页的视觉样式"
      - "处理数据库查询"
    answer: 0
    explanation: "HTML 是超文本标记语言，用来描述网页的结构和内容；样式由 CSS 负责，交互由 JavaScript 负责。"
  - question: "下列哪个写法用于声明当前文档是 HTML5 文档？"
    options:
      - "<!DOCTYPE html>"
      - "<html5>"
      - "<meta doctype=\"html\">"
    answer: 0
    explanation: "`<!DOCTYPE html>` 放在文档最顶部，告诉浏览器使用标准模式解析 HTML5 页面。"
---

HTML（HyperText Markup Language，超文本标记语言）是构建网页的基石。它用一系列**标签**描述页面的结构：哪里是标题、哪里是段落、哪里是图片或表单。

## 课程简介

本课程面向零基础学习者，从最简单的网页结构开始，逐步掌握文本排版、链接与图片、表单控件以及语义化页面布局等常用能力。学完后你可以独立编写结构清晰的静态页面，并为进一步学习 CSS 与 JavaScript 打下基础。

## 学习目标

完成本课程后，你将能够：

- 写出符合规范的 HTML5 文档骨架，理解 `head` 与 `body` 的作用
- 使用标题、段落、列表、表格、代码块等标签组织内容
- 正确使用链接、图片和相对路径 / 绝对路径
- 搭建包含输入框、单选框、下拉框和提交按钮的表单
- 使用语义化标签组织页面结构，提升可读性与 SEO 表现

## 章节顺序

1. 课程介绍与学习目标
2. HTML 文档结构与常用文本标签
3. 链接、图片与列表
4. 表单与输入控件
5. 语义化标签与页面结构

## 一个最小示例

```html
<!DOCTYPE html>
<html lang="zh-CN">
  <head>
    <meta charset="UTF-8" />
    <title>我的第一个页面</title>
  </head>
  <body>
    <h1>Hello, HTML!</h1>
    <p>这是一个段落。</p>
  </body>
</html>
```

> 小提示：把上面的代码保存为 `index.html`，双击用浏览器打开，就能看到你的第一个网页。
