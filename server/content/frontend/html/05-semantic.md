---
title: 语义化标签与页面结构
summary: 使用 header、nav、main、section、article、footer 等语义化标签组织页面，并了解表格与 SEO 基础。
quiz:
  - question: "下面哪个标签最适合表示页面的主体内容区域？"
    options:
      - "<main>"
      - "<div>"
      - "<section>"
    answer: 0
    explanation: "`<main>` 表示页面唯一的主要内容区，一个页面通常只出现一次。"
  - question: "在 HTML 表格中，表示表头的单元格标签是？"
    options:
      - "<th>"
      - "<td>"
      - "<tr>"
    answer: 0
    explanation: "`<th>` 表示表头单元格，`<td>` 表示普通数据单元格，`<tr>` 表示一行。"
---

语义化就是“用合适的标签表达合适的含义”。它让代码更易读，也有利于搜索引擎与读屏软件理解页面。

## 常见结构标签

| 标签 | 用法 |
| --- | --- |
| `<header>` | 页眉，可包含 Logo、标题、导航 |
| `<nav>` | 导航链接集合 |
| `<main>` | 页面主要内容，每个页面只应有一个 |
| `<section>` | 主题相关的区块，通常带标题 |
| `<article>` | 可独立分发的内容，如一篇博客、一条评论 |
| `<aside>` | 与主内容相关的侧边栏 |
| `<footer>` | 页脚，如版权声明、相关链接 |

## 页面骨架示例

```html
<body>
  <header>
    <nav>
      <a href="/">首页</a>
      <a href="/courses">课程</a>
    </nav>
  </header>

  <main>
    <article>
      <h1>HTML 语义化</h1>
      <p>语义化标签让页面结构一目了然。</p>
      <section>
        <h2>为什么要语义化</h2>
        <p>有利于 SEO、无障碍访问和团队协作。</p>
      </section>
    </article>
  </main>

  <aside>
    <h2>相关推荐</h2>
    <ul>
      <li><a href="/learn/css">CSS 基础</a></li>
    </ul>
  </aside>

  <footer>
    <p>&copy; 2026 BaldSquad</p>
  </footer>
</body>
```

## 表格

```html
<table>
  <thead>
    <tr>
      <th>标签</th>
      <th>含义</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td><code>&lt;header&gt;</code></td>
      <td>页眉</td>
    </tr>
    <tr>
      <td><code>&lt;footer&gt;</code></td>
      <td>页脚</td>
    </tr>
  </tbody>
</table>
```

表格只用于展示结构化数据，**不要**用表格做页面布局。

## SEO 与无障碍要点

- 一个页面只保留一个 `<h1>`，标题层级按 `h1 → h2 → h3` 递进
- 图片填写 `alt`，表单使用 `<label>` 关联输入框
- 配合 `<meta name="description">` 提供页面简介
- 使用语义化标签替代满屏的 `<div>`

> 恭喜你完成了 HTML 基础课程！接下来可以学习 CSS 基础，为页面添加美观的样式。
