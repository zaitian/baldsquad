---
title: 选择器与层叠优先级
summary: 掌握基础选择器、组合器、伪类，以及 CSS 层叠与优先级计算规则。
quiz:
  - question: "选择器 `ul li`（中间有空格）表示什么含义？"
    options:
      - "选中 ul 内部任意层级的 li 后代"
      - "只选中 ul 直接子级的 li"
      - "选中紧跟在 ul 后面的 li"
    answer: 0
    explanation: "空格表示后代选择器，`ul > li` 才是只选直接子级。"
  - question: "以下哪种选择器的优先级最高？"
    options:
      - "#header"
      - ".header"
      - "header"
    answer: 0
    explanation: "ID 选择器优先级高于类选择器与元素选择器，通常记为（1,0,0）>（0,1,0）>（0,0,1）。"
---

选择器决定“样式作用在哪些元素上”，是 CSS 最基础也最常用的能力。

## 基础选择器

```css
p {
  color: #374151;
}
.highlight {
  background: #fef08a;
}
#site-title {
  font-size: 24px;
}
input[type="email"] {
  border-color: #93c5fd;
}
```

| 类型 | 写法 | 示例 |
| --- | --- | --- |
| 元素选择器 | 标签名 | `h2` |
| 类选择器 | `.类名` | `.card` |
| ID 选择器 | `#id` | `#app` |
| 属性选择器 | `[attr]` / `[attr=值]` | `input[type="text"]` |
| 通用选择器 | `*` | `* { box-sizing: border-box; }` |

## 组合器

```css
/* 后代：ul 内部所有层级的 li */
ul li {
  list-style: square;
}

/* 直接子元素 */
.nav > li {
  display: inline-block;
}

/* 相邻兄弟：紧跟在 h2 后面的 p */
h2 + p {
  margin-top: 0;
}

/* 通用兄弟：h2 之后的所有 p */
h2 ~ p {
  color: #6b7280;
}
```

## 常用伪类与伪元素

```css
a:hover {
  color: #2563eb;
}
a:focus-visible {
  outline: 2px solid #2563eb;
}
li:first-child {
  font-weight: 600;
}
button:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}
input:invalid {
  border-color: #dc2626;
}
p::first-line {
  font-weight: 600;
}
.clearfix::after {
  content: "";
  display: block;
  clear: both;
}
```

## 层叠与优先级

当多条规则作用于同一个元素时，按下面的顺序决定最终样式：

1. **重要性**：`!important` 优先级最高（尽量少用）
2. **优先级**：行内样式 > ID > 类/属性/伪类 > 元素
3. **书写顺序**：优先级相同时，后面的规则覆盖前面的

```css
/* 优先级 (0,0,1) */
p {
  color: gray;
}
/* 优先级 (0,1,0)，胜出 */
.intro {
  color: #2563eb;
}
```

> 建议：优先使用类选择器，避免滥用 ID 和 `!important`，保持样式可预测。
