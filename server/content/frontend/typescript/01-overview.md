---
title: 课程介绍与学习目标
summary: 了解 TypeScript 的价值、编译流程与工程配置，明确课程学习目标。
quiz:
  - question: "TypeScript 与 JavaScript 的关系是？"
    options:
      - "TypeScript 是 JavaScript 的超集，最终会被编译为 JavaScript"
      - "TypeScript 是运行在浏览器中的全新语言，与 JavaScript 无关"
      - "TypeScript 只能在服务端运行"
    answer: 0
    explanation: "TypeScript 在 JavaScript 语法基础上增加了类型系统，编译后生成标准 JavaScript，可在任何支持 JS 的环境运行。"
  - question: "TypeScript 编译时会进行哪类检查？"
    options:
      - "静态类型检查"
      - "运行时内存回收"
      - "数据库连接检查"
    answer: 0
    explanation: "类型检查发生在编译阶段（静态检查），能提前发现拼写错误、参数不匹配等问题。"
---

JavaScript 灵活但缺少类型约束，大型项目容易出现“传错参数”“字段拼错”等问题。TypeScript 在 JavaScript 之上加入了静态类型系统，让编辑器能够提前提示错误并给出智能补全。

## 课程简介

本课程从零开始介绍 TypeScript 的核心概念：基础类型、接口与类型别名、泛型、类型收窄以及工程化配置。示例均以纯 TypeScript 代码为主，可以直接用 `tsc` 编译或在在线编辑器中体验。

## 学习目标

完成本课程后，你将能够：

- 说出 TypeScript 相比 JavaScript 的优势与适用场景
- 为变量、函数、数组正确标注基础类型与联合类型
- 使用 `interface` 与 `type` 描述对象和函数签名
- 编写带约束的泛型函数并使用常用工具类型
- 理解枚举、模块系统与 `tsconfig.json` 常用配置

## 安装与运行

```bash
# 全局安装编译器（也可以作为项目开发依赖安装）
npm install -g typescript

# 查看版本
tsc --version

# 编译单个文件，生成同名的 .js 文件
tsc hello.ts
node hello.js
```

## 第一个程序

```ts
function greet(name: string): string {
  return `Hello, ${name}!`;
}

console.log(greet("BaldSquad"));
```

> 小提示：在项目中建议把 `typescript` 安装为开发依赖，并通过 `npx tsc` 调用，避免团队成员版本不一致。
