---
title: 变量与数据类型
summary: 掌握 let、const 声明变量，以及数字、字符串、布尔值、数组和对象等常见数据类型。
quiz:
  - question: 下列哪个关键字声明的变量可以重新赋值？
    options:
      - const
      - let
      - final
    answer: 1
    explanation: let 声明的变量可以重新赋值；const 声明后不能指向新的值。
  - question: typeof "hello" 的结果是什么？
    options:
      - String
      - string
      - text
    answer: 1
    explanation: typeof 返回的小写字符串 "string"。
---

变量是存放数据的容器。在 JavaScript 中，推荐使用 `let` 和 `const` 声明变量。

## 声明变量

- `let`：声明的变量可以重新赋值。
- `const`：声明的变量一旦赋值就不能再修改（常量）。

```js run
let name = "小明";
name = "小红";
const pi = 3.14;

console.log(name);
console.log("圆周率约等于", pi);
```

## 基本数据类型

| 类型 | 示例 | 说明 |
| --- | --- | --- |
| number | `42`、`3.14` | 数字，不区分整数和小数 |
| string | `"hello"` | 字符串，使用引号包裹 |
| boolean | `true`、`false` | 布尔值，表示真或假 |
| object | `{ name: "Tom" }` | 对象，保存键值对 |
| array | `[1, 2, 3]` | 数组，有序的数据集合 |

```js run
const age = 18;
const price = 19.9;
const message = "欢迎学习 JavaScript";
const isStudent = true;
const hobbies = ["阅读", "跑步", "编程"];
const user = { name: "Tom", age: 18 };

console.log(typeof age, typeof message, typeof isStudent);
console.log(hobbies[0], user.name);
```

## 模板字符串

使用反引号 `` ` `` 可以在字符串中嵌入变量，写法比拼接更清晰：

```js run
const name = "BaldSquad";
const year = 2026;
console.log(`${name} 成立于 ${year} 年`);
```

> 注意：`const` 声明的对象内部属性仍然可以修改，只是不能把变量重新指向另一个对象。
