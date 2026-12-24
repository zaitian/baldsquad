---
title: Flex 布局
summary: 使用 Flexbox 解决一维布局问题，掌握主轴、交叉轴、对齐与弹性伸缩。
quiz:
  - question: "在 Flex 布局中，设置 `justify-content` 控制的是哪个方向的对齐？"
    options:
      - "主轴方向"
      - "交叉轴方向"
      - "元素层叠顺序"
    answer: 0
    explanation: "`justify-content` 控制主轴（默认水平）上的对齐，`align-items` 控制交叉轴上的对齐。"
  - question: "希望所有子项平均分配剩余空间、忽略内容宽度，`flex` 可以写成？"
    options:
      - "flex: 1"
      - "flex: none"
      - "flex: 0 0 auto"
    answer: 0
    explanation: "`flex: 1` 等价于 `flex: 1 1 0%`，子项会等分剩余空间。"
---

Flexbox（弹性盒子）非常适合导航栏、卡片列表、居中、表单行等一维布局。

## 基本用法

```html
<div class="toolbar">
  <span class="logo">BaldSquad</span>
  <nav class="links">
    <a href="/">首页</a>
    <a href="/courses">课程</a>
  </nav>
  <button class="login">登录</button>
</div>
```

```css
.toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding: 12px 20px;
}

.links {
  display: flex;
  gap: 12px;
}
```

## 容器常用属性

| 属性 | 作用 | 常用值 |
| --- | --- | --- |
| `flex-direction` | 主轴方向 | `row` / `column` |
| `justify-content` | 主轴对齐 | `flex-start` / `center` / `space-between` |
| `align-items` | 交叉轴对齐 | `center` / `flex-start` / `stretch` |
| `flex-wrap` | 是否换行 | `nowrap` / `wrap` |
| `gap` | 子项间距 | `8px` `16px` |

## 子项常用属性

```css
.card-row {
  display: flex;
  gap: 16px;
}

.card-row .main {
  flex: 1;
  min-width: 0;
}

.card-row .side {
  flex: 0 0 240px;
}
```

- `flex: 1`：自动伸缩并等分剩余空间
- `flex: 0 0 240px`：不放大不缩小，固定 240px
- 子项被内容撑破时，加 `min-width: 0` 允许其收缩

## 垂直居中

```css
.center {
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 200px;
}
```

## 响应式换行

```css
.cards {
  display: flex;
  flex-wrap: wrap;
  gap: 16px;
}

.cards .card {
  flex: 1 1 260px;
}
```

> 小提示：现代浏览器中 `gap` 在 Flex 容器上已经广泛支持，不必再用负 margin 模拟间距。
