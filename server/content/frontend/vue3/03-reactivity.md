---
title: 响应式基础：ref 与 reactive
summary: 理解 Vue 3 的响应式原理，学会使用 ref、reactive 和 computed。
quiz:
  - question: 在 script 中访问 ref 创建的数据应该怎么做？
    options:
      - count
      - count.value
      - count.get()
    answer: 1
    explanation: ref 返回一个响应式引用对象，脚本中需要通过 .value 读写。
---

响应式是 Vue 的灵魂。当响应式数据发生变化时，依赖它的模板和计算属性会自动更新。

## ref

`ref` 可以包装任意类型的值，在脚本中通过 `.value` 访问：

```js
import { ref } from "vue";

const count = ref(0);
count.value++;
console.log(count.value); // 1
```

在模板中会自动解包，无需写 `.value`：

```html
<p>{{ count }}</p>
```

## reactive

`reactive` 用于创建对象或数组类型的响应式数据，访问属性时不需要 `.value`：

```js
import { reactive } from "vue";

const user = reactive({
  name: "小明",
  age: 18,
});

user.age++;
```

> 注意：`reactive` 的响应式追踪对解构赋值会失效，解构时可以使用 `toRefs`。

## computed 计算属性

当某个值依赖其他响应式数据时，适合使用 `computed` 派生：

```js
import { ref, computed } from "vue";

const price = ref(100);
const count = ref(3);
const total = computed(() => price.value * count.value);

console.log(total.value); // 300
```

计算属性会缓存结果，只有依赖发生变化时才会重新计算。

## watch 侦听器

当数据变化需要执行副作用（例如请求接口）时，可以使用 `watch`：

```js
import { ref, watch } from "vue";

const keyword = ref("");

watch(keyword, (newValue, oldValue) => {
  console.log("搜索关键字变化：", oldValue, "->", newValue);
});
```
