---
title: 盒模型与常用单位
summary: 理解 content、padding、border、margin 组成的盒模型，掌握 box-sizing 与常见长度单位。
quiz:
  - question: "设置 `box-sizing: border-box` 后，元素的 width 包含哪些部分？"
    options:
      - "内容 + padding + border"
      - "仅包含内容区"
      - "内容 + margin"
    answer: 0
    explanation: "border-box 下 width 包含 content、padding 和 border，但不包含 margin，布局计算更直观。"
  - question: "下列哪个单位相对于根元素（html）的字体大小？"
    options:
      - "rem"
      - "em"
      - "px"
    answer: 0
    explanation: "rem 相对于根元素字体大小；em 相对于当前元素或父元素的字体大小。"
---

在 CSS 中，每个元素都被看作一个矩形盒子，由内到外依次是：内容区、内边距、边框、外边距。

## 盒模型示意图

```
┌───────────────────────────────┐
│            margin             │
│  ┌─────────────────────────┐  │
│  │         border          │  │
│  │  ┌───────────────────┐  │  │
│  │  │      padding      │  │  │
│  │  │  ┌─────────────┐  │  │  │
│  │  │  │   content   │  │  │  │
│  │  │  └─────────────┘  │  │  │
│  │  └───────────────────┘  │  │
│  └─────────────────────────┘  │
└───────────────────────────────┘
```

```css
.box {
  width: 200px;
  padding: 16px;
  border: 1px solid #cbd5e1;
  margin: 12px auto;
  box-sizing: border-box;
}
```

- 默认 `box-sizing: content-box`：`width` 只计算内容区，加上 padding 与 border 后实际宽度会变大
- 推荐全局设置 `*, *::before, *::after { box-sizing: border-box; }`

## 常用长度单位

| 单位 | 说明 | 场景 |
| --- | --- | --- |
| `px` | 像素 | 边框、图标等固定尺寸 |
| `%` | 相对父元素 | 宽度、流式布局 |
| `rem` | 相对根元素字体大小 | 间距、字体，方便整体缩放 |
| `em` | 相对当前字体大小 | 组件内部相对间距 |
| `vw` / `vh` | 相对视口宽高 | 全屏布局 |

## display 常见取值

```css
.block {
  display: block;
}
.inline {
  display: inline;
}
.inline-block {
  display: inline-block;
}
.hidden {
  display: none;
}
```

## 背景与边框

```css
.card {
  background: linear-gradient(135deg, #eff6ff, #f5f3ff);
  border: 1px solid #dbeafe;
  border-radius: 12px;
  box-shadow: 0 4px 12px rgba(15, 23, 42, 0.08);
}
```

> 小提示：`margin: 0 auto` 可以让有固定宽度的块级元素水平居中。
