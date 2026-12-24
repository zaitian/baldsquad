---
title: 函数与作用域
summary: 学习函数的声明、参数、返回值、箭头函数以及作用域的基本概念。
quiz:
  - question: 箭头函数中如果函数体只有一个表达式，可以省略什么？
    options:
      - 参数
      - return 关键字和大括号
      - 调用括号
    answer: 1
    explanation: 单表达式箭头函数可以写成 (n) => n * n，自动返回表达式结果。
---

函数是把一段可复用的逻辑封装起来的工具。合理使用函数可以让代码更清晰、更易维护。

## 函数声明与调用

```js run
function greet(name) {
  return "你好，" + name + "！";
}

console.log(greet("小明"));
console.log(greet("BaldSquad"));
```

## 参数与默认值

如果调用函数时没有传入参数，可以给它设置默认值：

```js run
function add(a, b = 10) {
  return a + b;
}

console.log(add(5));
console.log(add(5, 20));
```

## 箭头函数

箭头函数写法更简洁，常用于回调和数组方法：

```js run
const square = (n) => n * n;
const multiply = (a, b) => {
  return a * b;
};

console.log(square(6));
console.log(multiply(3, 4));
```

## 作用域

使用 `let` 或 `const` 声明的变量具有块级作用域，只在声明它的代码块 `{}` 内有效：

```js run
const outside = "外部";

if (true) {
  const inside = "内部";
  console.log(outside, inside);
}

// console.log(inside); // 这里会报错，inside 只在 if 块内有效
```

## 综合练习

结合前面学过的数组方法，编写一个求平均分的函数：

```js run
function average(scores) {
  const total = scores.reduce((sum, n) => sum + n, 0);
  return (total / scores.length).toFixed(2);
}

console.log("平均分：", average([90, 85, 77, 92]));
```

> 恭喜你完成了 JavaScript 入门教程！接下来可以继续学习 [Vue 3 快速入门](/course/vue3) 。
