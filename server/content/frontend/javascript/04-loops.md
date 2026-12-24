---
title: 循环与数组
summary: 掌握 for、while 循环和常用数组方法，学会遍历与处理一组数据。
quiz:
  - question: 哪个数组方法用于筛选符合条件的元素？
    options:
      - map
      - filter
      - push
    answer: 1
    explanation: filter 会根据回调函数的返回值保留符合条件的元素，返回一个新数组。
---

当我们需要重复执行某段代码，或者处理数组中的每一项数据时，就需要用到循环。

## for 循环

```js run
for (let i = 1; i <= 5; i++) {
  console.log("第 " + i + " 次循环");
}
```

## while 循环

```js run
let count = 3;
while (count > 0) {
  console.log("倒计时", count);
  count--;
}
console.log("开始！");
```

## 遍历数组

最常用的方式是 `for...of` 和数组的 `forEach` 方法：

```js run
const fruits = ["苹果", "香蕉", "橙子"];

for (const fruit of fruits) {
  console.log("我喜欢吃", fruit);
}

fruits.forEach((fruit, index) => {
  console.log(index, fruit);
});
```

## 常用数组方法

- `push`：在末尾添加元素。
- `map`：把每个元素转换为新值，返回新数组。
- `filter`：筛选符合条件的元素。
- `reduce`：把数组归约为一个值。

```js run
const numbers = [1, 2, 3, 4, 5, 6];
const even = numbers.filter((n) => n % 2 === 0);
const doubled = even.map((n) => n * 2);
const sum = doubled.reduce((total, n) => total + n, 0);

console.log("偶数：", even);
console.log("翻倍：", doubled);
console.log("总和：", sum);
```

> 小提示：`map` 和 `filter` 不会修改原数组，而是返回一个新数组。
