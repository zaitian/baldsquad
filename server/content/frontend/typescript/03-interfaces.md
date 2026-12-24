---
title: 接口、类型别名与函数类型
summary: 使用 interface 与 type 描述对象结构，掌握可选属性、只读属性与函数签名。
quiz:
  - question: "在 interface 中表示“可选属性”的符号是？"
    options:
      - "属性名后加 ?"
      - "属性名后加 !"
      - "属性名后加 *"
    answer: 0
    explanation: "`email?: string` 表示 email 属性可以不存在；`!` 是可选链/非空断言相关语法，不是可选属性声明。"
  - question: "希望某个对象属性只读不可修改，应该使用哪个修饰符？"
    options:
      - "readonly"
      - "protected"
      - "final"
    answer: 0
    explanation: "`readonly` 修饰的属性只能在初始化时赋值，之后赋值会报类型错误。"
---

当数据变复杂时，我们需要为对象“画像”。`interface` 和 `type` 都可以描述对象结构。

## interface

```ts
interface Course {
  id: number;
  title: string;
  summary?: string; // 可选属性
  readonly slug: string; // 只读属性
}

const course: Course = {
  id: 1,
  title: "TypeScript 入门",
  slug: "typescript",
};
```

尝试修改 `course.slug = "other"` 会被编译器拒绝。

## 扩展与合并

```ts
interface BaseEntity {
  id: number;
  createdAt: string;
}

interface Chapter extends BaseEntity {
  title: string;
  duration: number;
}
```

同名 `interface` 会自动合并，适合扩展第三方类型；而 `type` 不允许重复声明。

## type 类型别名

```ts
type CourseStatus = "draft" | "review" | "published";

type CourseSummary = {
  id: number;
  title: string;
  status: CourseStatus;
};
```

- `interface` 更适合描述对象与类的契约
- `type` 更适合联合类型、交叉类型与工具类型组合

## 函数类型

```ts
type Formatter = (value: number) => string;

const formatPrice: Formatter = (value) => `¥${value.toFixed(2)}`;

interface ApiHandler {
  (req: { path: string }, res: { json: (data: unknown) => void }): void;
}
```

## 类型收窄

```ts
type Result = { ok: true; data: string } | { ok: false; error: string };

function handle(result: Result) {
  if (result.ok) {
    console.log(result.data); // 收窄为成功分支
  } else {
    console.error(result.error);
  }
}
```

`typeof`、`instanceof`、`in` 以及判别式联合都是常用收窄手段。

> 小提示：描述后端返回数据结构时，可以先用 `interface` 建模，再结合联合类型表达不同状态。
