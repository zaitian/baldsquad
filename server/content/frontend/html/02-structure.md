---
title: HTML 文档结构与常用文本标签
summary: 掌握 HTML5 文档骨架、head 中的元信息，以及标题、段落、强调、代码等文本标签。
quiz:
  - question: "一个 `<title>` 标签应该放在哪个标签中？"
    options:
      - "<head>"
      - "<body>"
      - "<footer>"
    answer: 0
    explanation: "`<title>` 描述页面标题，属于文档的元信息，应该放在 `<head>` 中。"
  - question: "下列哪个标签用于表示一段代码？"
    options:
      - "<code>"
      - "<text>"
      - "<script>"
    answer: 0
    explanation: "`<code>` 用于行内代码，多行代码通常配合 `<pre>` 使用；`<script>` 用于引入或编写脚本。"
---

每个 HTML 文档都有固定的骨架：`<!DOCTYPE html>` 声明文档类型，`<html>` 是根元素，内部包含 `<head>` 和 `<body>` 两部分。

## 文档骨架

```html
<!DOCTYPE html>
<html lang="zh-CN">
  <head>
    <meta charset="UTF-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1.0" />
    <meta name="description" content="页面简介，用于搜索引擎展示" />
    <title>页面标题</title>
  </head>
  <body>
    <h1>页面正文</h1>
  </body>
</html>
```

- `charset="UTF-8"`：避免中文乱码，必须放在 `head` 的前部
- `viewport`：让页面在移动端按设备宽度缩放
- `lang`：声明页面语言，有助于无障碍朗读与搜索引擎识别

## 标题与段落

标题从 `<h1>` 到 `<h6>` 共六级，`<h1>` 通常作为页面主标题，一个页面最好只出现一次。

```html
<h1>一级标题</h1>
<h2>二级标题</h2>
<p>这是一段正文，段落之间会自动换行。</p>
<p>需要手动换行时可以使用 <br />，需要分割线可以使用 <hr />。</p>
```

## 文本强调与组合

| 标签 | 含义 |
| --- | --- |
| `<strong>` | 重要内容，浏览器默认加粗 |
| `<em>` | 强调语气，浏览器默认斜体 |
| `<mark>` | 高亮文本 |
| `<code>` | 行内代码 |
| `<pre>` | 保留空白与换行的预格式化文本 |
| `<blockquote>` | 引用段落 |

## 代码与引用示例

```html
<p>运行 <code>npm install</code> 安装依赖。</p>

<pre><code>console.log("Hello");</code></pre>

<blockquote>
  <p>好代码本身就是最好的文档。</p>
</blockquote>
```

> 小提示：`<div>` 和 `<span>` 本身没有语义，只用于配合 CSS 进行布局和样式控制。
