---
title: 课程介绍与学习目标
summary: 认识 CSS 在网页中的职责，了解三种引入方式并明确课程学习目标。
quiz:
  - question: "CSS 的主要作用是什么？"
    options:
      - "控制网页的样式与布局"
      - "描述网页的结构"
      - "处理数据库读写"
    answer: 0
    explanation: "CSS（层叠样式表）用来控制网页的颜色、字体、间距与布局等视觉表现。"
  - question: "在实际项目中最推荐使用哪种方式引入 CSS？"
    options:
      - "外部样式表（link 引入 .css 文件）"
      - "行内 style 属性"
      - "在 head 中写大量 style 标签"
    answer: 0
    explanation: "外部样式表便于复用与缓存，也方便团队维护，行内样式只适合个别动态场景。"
---

HTML 负责页面的内容结构，CSS（Cascading Style Sheets，层叠样式表）负责页面的视觉表现：颜色、字体、间距、边框、布局与动画。

## 课程简介

本课程从选择器与层叠规则讲起，逐步深入盒模型、Flex 布局、Grid 布局和响应式设计，并通过常见页面组件示例帮助你把知识用到真实项目中。

## 学习目标

完成本课程后，你将能够：

- 使用基础选择器、组合器与伪类精确选中元素
- 理解层叠、优先级与继承，能排查样式冲突
- 用盒模型控制元素尺寸与间距
- 使用 Flex 和 Grid 完成常见页面布局
- 通过媒体查询实现移动端适配

## 三种引入方式

```html
<!-- 外部样式表：推荐 -->
<link rel="stylesheet" href="/css/main.css" />

<!-- 内部样式表 -->
<style>
  p {
    color: #2563eb;
  }
</style>

<!-- 行内样式：优先级最高，但不利于复用 -->
<p style="color: red">红色文字</p>
```

## 一条规则的结构

```css
.card {
  padding: 16px;
  border: 1px solid #e5e7eb;
  border-radius: 12px;
  background: #ffffff;
}
```

- `.card` 是选择器，决定这条规则作用于哪些元素
- `{}` 内是声明块，每条声明的格式为 `属性: 值;`

> 小提示：建议把样式写在独立的 `.css` 文件中，并在 `head` 中引入。
