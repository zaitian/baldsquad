---
title: 运算符与条件判断
summary: 学习算术、比较、逻辑运算符，以及 if / else 和 switch 条件语句。
quiz:
  - question: 1 === "1" 的结果是什么？
    options:
      - "true"
      - "false"
      - 抛出错误
    answer: 1
    explanation: === 是严格相等，类型不同直接返回 false。
---

程序需要根据条件执行不同的逻辑，同时也要进行各种计算。JavaScript 提供了丰富的运算符和条件语句。

## 算术与比较运算符

| 运算符 | 含义 | 示例 |
| --- | --- | --- |
| `+ - * /` | 加、减、乘、除 | `10 / 3` |
| `%` | 取余 | `10 % 3` |
| `===` | 严格相等 | `1 === "1"` 为 false |
| `!==` | 严格不等 | `1 !== 2` 为 true |
| `>`、`<` | 大于、小于 | `3 > 2` |

推荐使用 `===` 进行比较，避免隐式类型转换带来的问题。

## if / else 条件语句

```js run
const score = 85;

if (score >= 90) {
  console.log("优秀");
} else if (score >= 60) {
  console.log("及格");
} else {
  console.log("需要努力");
}
```

## 逻辑运算符

- `&&`：并且，两边都为真才为真。
- `||`：或者，只要有一边为真就为真。
- `!`：取反。

```js run
const age = 20;
const hasTicket = true;

if (age >= 18 && hasTicket) {
  console.log("可以入场");
} else {
  console.log("不能入场");
}
```

## switch 语句

当需要判断同一个变量是否等于多个固定值时，可以使用 `switch`：

```js run
const day = 3;

switch (day) {
  case 1:
    console.log("星期一");
    break;
  case 2:
    console.log("星期二");
    break;
  default:
    console.log("其他日期");
}
```

> 提示：`switch` 中别忘了写 `break`，否则会继续执行后面的分支。
