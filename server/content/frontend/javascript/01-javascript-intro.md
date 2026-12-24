---
title: 认识 JavaScript
summary: 了解 JavaScript 的用途、运行环境以及如何在浏览器和 Node.js 中运行代码。
quiz:
  - question: JavaScript 主要负责网页的哪一部分？
    options:
      - 页面结构
      - 页面交互行为
      - 页面样式
    answer: 1
    explanation: HTML 负责结构，CSS 负责样式，JavaScript 负责交互行为。
---

JavaScript 是一种运行在浏览器和服务器端的脚本语言，是 Web 开发的三大核心技术之一：HTML 负责结构，CSS 负责样式，JavaScript 负责交互行为。

## 为什么学习 JavaScript

- **浏览器原生支持**：所有现代浏览器都内置 JavaScript 引擎。
- **全栈开发**：借助 Node.js，JavaScript 可以编写后端服务。
- **生态丰富**：拥有 Vue、React、Express 等大量成熟框架和库。

## 第一个 JavaScript 程序

JavaScript 代码可以直接写在 HTML 的 `<script>` 标签中，也可以保存为 `.js` 文件后引入。下面是一个简单的例子：

```js run
console.log("Hello, BaldSquad!");
console.log("1 + 2 =", 1 + 2);
```

点击代码块右上角的「运行」按钮，就能看到输出结果。

## 注释

注释用于解释代码，不会被执行。JavaScript 支持两种注释写法：

```js run
// 单行注释
/* 这是
   多行注释 */
console.log("注释不会影响程序运行");
```

> 小提示：学习编程最好的方式就是多动手运行代码。试着修改示例中的字符串，看看输出有什么变化。
