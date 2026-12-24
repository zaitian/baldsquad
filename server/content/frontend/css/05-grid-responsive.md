---
title: Grid 与响应式设计
summary: 使用 CSS Grid 构建二维布局，并通过媒体查询实现移动端适配。
quiz:
  - question: "`grid-template-columns: repeat(3, 1fr)` 表示什么？"
    options:
      - "划分为 3 列等宽网格"
      - "划分为 3 行等高网格"
      - "每个元素占 3 列"
    answer: 0
    explanation: "`repeat(3, 1fr)` 把可用宽度分成 3 等份，生成 3 个等宽的列轨道。"
  - question: "移动优先的响应式写法通常使用哪种媒体查询？"
    options:
      - "min-width（从窄屏向上覆盖）"
      - "max-width（从宽屏向下覆盖）"
      - "print"
    answer: 0
    explanation: "移动优先先写小屏样式，再用 `min-width` 逐步为大屏增强布局。"
---

CSS Grid 是二维布局系统，适合整页框架、卡片网格和表单布局。结合媒体查询，可以让页面在手机、平板与桌面上都表现出色。

## Grid 基础

```html
<div class="grid">
  <div class="item">1</div>
  <div class="item">2</div>
  <div class="item">3</div>
  <div class="item">4</div>
</div>
```

```css
.grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 16px;
}

.item {
  background: #eff6ff;
  border-radius: 10px;
  padding: 24px;
  text-align: center;
}
```

## 行与区域

```css
.layout {
  display: grid;
  grid-template-columns: 220px minmax(0, 1fr);
  grid-template-rows: 64px 1fr 48px;
  grid-template-areas:
    "sidebar header"
    "sidebar main"
    "sidebar footer";
  min-height: 100vh;
  gap: 12px;
}

.layout .header {
  grid-area: header;
}
.layout .sidebar {
  grid-area: sidebar;
}
.layout .main {
  grid-area: main;
  min-width: 0;
}
.layout .footer {
  grid-area: footer;
}
```

## 媒体查询与移动优先

```css
/* 默认：小屏单列 */
.course-grid {
  display: grid;
  grid-template-columns: 1fr;
  gap: 16px;
}

/* 平板：两列 */
@media (min-width: 640px) {
  .course-grid {
    grid-template-columns: repeat(2, 1fr);
  }
}

/* 桌面：三列 */
@media (min-width: 1024px) {
  .course-grid {
    grid-template-columns: repeat(3, 1fr);
  }
}
```

## 响应式小技巧

- 图片使用 `max-width: 100%; height: auto;` 防止撑破容器
- 长代码块和表格使用 `overflow-x: auto` 支持横向滚动
- 导航在窄屏可以折叠成抽屉或汉堡菜单
- 使用 `clamp()` 控制标题字号自动缩放：`font-size: clamp(20px, 4vw, 32px);`

```css
.responsive-title {
  font-size: clamp(20px, 4vw, 32px);
  line-height: 1.3;
}
```

> 恭喜你完成 CSS 基础课程！建议接着学习 JavaScript，让页面具备交互能力。
