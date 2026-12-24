---
title: 泛型与常用工具类型
summary: 编写可复用的泛型函数与接口，理解泛型约束，并熟悉 Partial、Pick、Omit 等工具类型。
quiz:
  - question: "泛型 `function identity<T>(value: T): T` 的作用是什么？"
    options:
      - "在保持输入输出类型一致的前提下复用代码"
      - "把任意类型转换为 string"
      - "关闭类型检查"
    answer: 0
    explanation: "泛型让函数在调用时确定具体类型，`<T>` 保证参数与返回值使用同一个类型。"
  - question: "哪个工具类型可以把所有属性变为可选？"
    options:
      - "Partial<T>"
      - "Required<T>"
      - "Readonly<T>"
    answer: 0
    explanation: "`Partial<T>` 将 T 的所有属性变为可选，常用于更新接口的参数类型。"
---

泛型让我们写出“类型安全又通用”的代码，避免用 `any` 牺牲类型信息。

## 泛型函数

```ts
function first<T>(items: T[]): T | undefined {
  return items[0];
}

const n = first([1, 2, 3]); // number | undefined
const s = first(["a", "b"]); // string | undefined
```

## 泛型约束

```ts
function pickField<T, K extends keyof T>(obj: T, key: K): T[K] {
  return obj[key];
}

const course = { id: 1, title: "TS", level: "beginner" };
const title = pickField(course, "title"); // string
```

`K extends keyof T` 保证传入的 key 一定存在于对象上。

## 泛型接口与类

```ts
interface PageResult<T> {
  items: T[];
  total: number;
  page: number;
  pageSize: number;
}

interface ApiResponse<T> {
  code: number;
  message: string;
  data: T;
}
```

```ts
async function request<T>(url: string): Promise<ApiResponse<T>> {
  const res = await fetch(url);
  return res.json();
}

const page = await request<PageResult<Course>>("/api/admin/courses");
```

## 常用工具类型

```ts
interface Chapter {
  id: number;
  title: string;
  slug: string;
  content: string;
  status: "draft" | "published";
}

type PartialChapter = Partial<Chapter>; // 所有属性可选
type ChapterPreview = Pick<Chapter, "id" | "title" | "status">; // 只取部分属性
type ChapterInput = Omit<Chapter, "id">; // 去掉 id
type StatusMap = Record<Chapter["status"], string>; // 映射类型
type ReadonlyChapter = Readonly<Chapter>; // 全部只读

function updateChapter(id: number, patch: PartialChapter) {
  return { id, patch };
}
```

## 泛型的默认类型

```ts
interface TableColumn<T, V = string> {
  key: keyof T;
  label: string;
  format?: (value: V) => string;
}
```

> 小提示：不要为了“显得高级”而滥用复杂泛型，先从 `Partial`、`Pick`、`Omit` 这些实用工具类型用起。
