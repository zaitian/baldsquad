---
title: 模板语法与数据绑定
summary: 学习插值、属性绑定、事件绑定、条件渲染和列表渲染等 Vue 模板语法。
quiz:
  - question: 动态绑定属性推荐使用哪种简写？
    options:
      - ":"
      - "@"
      - "#"
    answer: 0
    explanation: v-bind 可以简写为冒号，例如 :src="url"。
---

Vue 使用基于 HTML 的模板语法，把 DOM 和数据状态绑定起来。

## 文本与属性绑定

- `{{ }}`：文本插值。
- `v-bind:属性` 或简写 `:属性`：动态绑定属性。
- `v-on:事件` 或简写 `@事件`：绑定事件监听器。

```html
<template>
  <img :src="avatar" :alt="name" />
  <a :href="link" target="_blank">{{ linkText }}</a>
  <button @click="sayHello">打个招呼</button>
</template>

<script setup>
import { ref } from "vue";

const avatar = ref("https://example.com/avatar.png");
const name = ref("BaldSquad");
const link = ref("https://vuejs.org");
const linkText = ref("Vue 官网");

function sayHello() {
  alert(`你好，${name.value}！`);
}
</script>
```

## 条件渲染

使用 `v-if`、`v-else-if`、`v-else` 根据条件显示或隐藏元素：

```html
<p v-if="score >= 90">优秀</p>
<p v-else-if="score >= 60">及格</p>
<p v-else>需要努力</p>
```

如果只是想切换显示状态，可以使用 `v-show`，它通过 CSS 的 `display` 控制显示。

## 列表渲染

使用 `v-for` 渲染数组或对象，记得为每一项提供唯一的 `key`：

```html
<ul>
  <li v-for="course in courses" :key="course.id">
    {{ course.title }}
  </li>
</ul>
```

```js
const courses = [
  { id: 1, title: "JavaScript 入门" },
  { id: 2, title: "Vue 3 快速入门" },
];
```

## 双向绑定

表单元素可以使用 `v-model` 实现双向绑定：

```html
<input v-model="username" placeholder="请输入用户名" />
<p>当前输入：{{ username }}</p>
```

> 提示：`v-if` 是真正的条件渲染，切换时元素会被销毁和重建；`v-show` 只是修改样式，适合频繁切换的场景。
