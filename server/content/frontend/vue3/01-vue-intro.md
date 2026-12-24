---
title: 第一个 Vue 3 应用
summary: 了解 Vue 的核心思想，通过 CDN 方式创建第一个 Vue 3 页面。
quiz:
  - question: Vue 的核心特性是什么？
    options:
      - 数据驱动视图
      - 只能运行在 Node.js 中
      - 必须配合 jQuery 使用
    answer: 0
    explanation: Vue 通过响应式数据驱动视图更新，开发者只需要关注数据状态。
---

Vue 是一款用于构建用户界面的渐进式 JavaScript 框架。它的核心思想是**数据驱动视图**：当数据发生变化时，页面会自动更新。

## 引入 Vue

学习阶段最简单的方式是通过 CDN 引入 Vue，直接创建一个 HTML 文件：

```html
<!DOCTYPE html>
<html lang="zh-CN">
  <head>
    <meta charset="UTF-8" />
    <title>第一个 Vue 应用</title>
    <script src="https://unpkg.com/vue@3/dist/vue.global.js"></script>
  </head>
  <body>
    <div id="app">
      <h1>{{ message }}</h1>
      <button @click="count++">点击了 {{ count }} 次</button>
    </div>
    <script>
      const { createApp, ref } = Vue;
      createApp({
        setup() {
          const message = ref("Hello Vue 3!");
          const count = ref(0);
          return { message, count };
        },
      }).mount("#app");
    </script>
  </body>
</html>
```

## 代码解析

1. `createApp` 创建一个 Vue 应用实例。
2. `mount("#app")` 将应用挂载到页面上的 `#app` 元素。
3. `ref(0)` 创建一个响应式数据，修改它的 `.value` 会触发视图更新。
4. `{{ message }}` 是插值表达式，用于显示数据。
5. `@click` 是事件绑定，等价于 `v-on:click`。

## 使用 Vite 创建工程

实际项目通常使用 Vite 创建单文件组件工程：

```bash
npm create vue@latest my-app
cd my-app
npm install
npm run dev
```

> 小提示：Vue 3 推荐使用组合式 API（`setup`），它让逻辑组织更灵活、更易复用。
