---
title: 枚举、模块与工程配置
summary: 了解 enum 的用法与替代方案、ES Module 导出导入，以及 tsconfig 常用配置项。
quiz:
  - question: "在 TypeScript 项目中启用严格模式检查的配置项是？"
    options:
      - "\"strict\": true"
      - "\"strictMode\": true"
      - "\"safe\": true"
    answer: 0
    explanation: "`tsconfig.json` 中设置 `\"strict\": true` 可开启一系列严格类型检查选项。"
  - question: "哪种写法定义的是字符串枚举？"
    options:
      - "enum Status { Draft = \"draft\", Published = \"published\" }"
      - "enum Status { Draft, Published }"
      - "type Status = enum { draft, published }"
    answer: 0
    explanation: "给出字符串初始值即为字符串枚举，编译后得到更易读的值，也便于与后端状态值对应。"
---

## 枚举 enum

```ts
enum Level {
  Beginner = "beginner",
  Intermediate = "intermediate",
  Advanced = "advanced",
}

function levelText(level: Level): string {
  return level === Level.Beginner ? "入门" : level === Level.Advanced ? "高级" : "进阶";
}
```

现代项目中也常用“常量对象 + 联合类型”代替枚举：

```ts
const Levels = {
  Beginner: "beginner",
  Intermediate: "intermediate",
  Advanced: "advanced",
} as const;

type Level = (typeof Levels)[keyof typeof Levels];
```

## 模块导入导出

```ts
// utils/format.ts
export function formatDate(value: Date): string {
  return value.toISOString().slice(0, 10);
}

export interface FormatOptions {
  withTime?: boolean;
}

export default function format(value: number): string {
  return `¥${value.toFixed(2)}`;
}
```

```ts
// main.ts
import format, { formatDate, type FormatOptions } from "./utils/format";

const options: FormatOptions = { withTime: true };
console.log(format(12.5), formatDate(new Date()));
```

## tsconfig.json 常用配置

```json
{
  "compilerOptions": {
    "target": "ES2022",
    "module": "ESNext",
    "moduleResolution": "Bundler",
    "strict": true,
    "noUnusedLocals": true,
    "noUncheckedIndexedAccess": true,
    "skipLibCheck": true,
    "esModuleInterop": true,
    "outDir": "dist",
    "sourceMap": true
  },
  "include": ["src/**/*.ts"]
}
```

| 配置 | 作用 |
| --- | --- |
| `target` | 编译产物的 ECMAScript 版本 |
| `module` / `moduleResolution` | 模块语法与解析策略 |
| `strict` | 开启全部严格检查，推荐新项目开启 |
| `skipLibCheck` | 跳过第三方声明文件的类型检查，加快编译 |
| `sourceMap` | 生成 source map，便于调试 |

## 与 JavaScript 渐进共存

- 允许部分文件为 `.js`：开启 `allowJs`，逐步迁移
- 第三方库类型：使用 `@types/*` 包，例如 `npm i -D @types/node`
- 运行 `.ts` 开发时可用 `tsx` 或 `vite-node`，构建时再交给 `tsc` 或打包工具

> 恭喜你完成 TypeScript 入门课程！接下来可以尝试在 Vue 或 Node.js 项目中使用 TypeScript。
