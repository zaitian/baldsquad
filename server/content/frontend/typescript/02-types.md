---
title: 基础类型与类型推断
summary: 掌握原始类型、数组与元组、联合类型和字面量类型，并理解类型推断的工作方式。
quiz:
  - question: "以下哪种类型表示“可以是字符串或数字”？"
    options:
      - "string | number"
      - "string & number"
      - "string, number"
    answer: 0
    explanation: "`|` 表示联合类型，`string | number` 表示值可以是字符串或数字之一。"
  - question: "函数没有返回值时，返回类型应标注为？"
    options:
      - "void"
      - "null"
      - "undefined"
    answer: 0
    explanation: "`void` 表示函数不返回有意义的值；`never` 表示永远不会正常返回。"
---

TypeScript 在 JavaScript 原始类型的基础上提供了更精确的类型表达能力。

## 原始类型

```ts
const username: string = "小明";
const age: number = 18;
const isStudent: boolean = true;
const big: bigint = 100n;
const nothing: null = null;
const notSet: undefined = undefined;
```

## 数组与元组

```ts
const tags: string[] = ["前端", "TypeScript"];
const scores: Array<number> = [90, 85, 88];

// 元组：长度固定、每个位置类型固定
const point: [number, number] = [120, 340];
const entry: [string, number] = ["age", 18];
```

## 联合类型与字面量类型

```ts
type Level = "beginner" | "intermediate" | "advanced";

function labelOf(level: Level): string {
  switch (level) {
    case "beginner":
      return "入门";
    case "intermediate":
      return "进阶";
    case "advanced":
      return "高级";
  }
}

let id: string | number = 1;
id = "abc";
```

使用字面量联合类型可以把后端约定好的枚举值限制在固定范围内，避免拼写错误。

## 类型推断

大多数时候不需要手动标注，TypeScript 会根据初始值推断类型：

```ts
let count = 0; // 推断为 number
count = 1;

const names = ["小明", "小红"]; // 推断为 string[]
```

函数参数无法推断时必须显式标注：

```ts
function add(a: number, b: number) {
  return a + b; // 返回值推断为 number
}
```

## 特殊类型

| 类型 | 含义 |
| --- | --- |
| `any` | 关闭类型检查，尽量避免使用 |
| `unknown` | 未知类型，使用前必须先收窄类型 |
| `never` | 永远不会返回值，如始终抛出异常的函数 |
| `void` | 没有返回值 |

```ts
function fail(message: string): never {
  throw new Error(message);
}

function parse(raw: unknown): number {
  if (typeof raw === "string") {
    return Number(raw);
  }
  return 0;
}
```

> 小提示：优先让 TypeScript 自动推断；只在函数参数、导出 API 和复杂对象处显式标注类型。
