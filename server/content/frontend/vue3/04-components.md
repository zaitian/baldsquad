---
title: 组件与 Props
summary: 学习如何拆分组件、通过 props 传递数据、通过 emit 触发事件。
quiz:
  - question: 子组件向父组件传递数据，推荐使用什么方式？
    options:
      - 直接修改 props
      - 触发 emit 事件
      - 操作 DOM
    answer: 1
    explanation: Vue 遵循单向数据流，子组件通过 emit 事件通知父组件。
---

组件是 Vue 应用的基本构建单元。把页面拆分成可复用的组件，可以让代码更清晰、更易维护。

## 定义一个组件

在 `src/components` 下创建一个 `CourseCard.vue`：

```vue
<script setup>
defineProps({
  title: { type: String, required: true },
  summary: { type: String, default: "" },
  level: { type: String, default: "beginner" },
});

const emit = defineEmits(["start"]);

function handleClick() {
  emit("start", "开始学习");
}
</script>

<template>
  <div class="card">
    <h3>{{ title }}</h3>
    <p>{{ summary }}</p>
    <span class="level">{{ level }}</span>
    <button @click="handleClick">开始学习</button>
  </div>
</template>

<style scoped>
.card {
  padding: 16px;
  border: 1px solid #e5e7eb;
  border-radius: 8px;
}
</style>
```

## 在父组件中使用

```vue
<script setup>
import CourseCard from "@/components/CourseCard.vue";

function onStart(message) {
  console.log(message);
}
</script>

<template>
  <CourseCard
    title="Vue 3 快速入门"
    summary="从零开始学习 Vue 3"
    level="intermediate"
    @start="onStart"
  />
</template>
```

## 组件通信要点

- 父传子：使用 **props**，数据是单向流动的。
- 子传父：使用 **emit** 触发事件，父组件监听事件。
- 插槽：使用 `<slot>` 分发内容，提高组件灵活性。

> 提示：`<script setup>` 中的 `defineProps` 和 `defineEmits` 是编译宏，不需要手动导入。
