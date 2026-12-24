---
title: 课程介绍与学习目标
summary: 理解 REST 的核心思想与 API 设计目标，明确课程内容的整体结构。
quiz:
  - question: "REST 架构风格中，一切设计的核心是什么？"
    options:
      - "资源"
      - "数据库表"
      - "服务器进程"
    answer: 0
    explanation: "REST 以“资源”为中心，用 URI 标识资源，用 HTTP 方法表达对资源的操作。"
  - question: "RESTful API 通常使用哪种数据格式进行交互？"
    options:
      - "JSON"
      - "SQL"
      - "HTML 表单"
    answer: 0
    explanation: "JSON 结构清晰、跨语言支持好，是现代 RESTful API 最常用的表示格式。"
---

REST（Representational State Transfer，表述性状态转移）是一种面向资源的 API 设计风格。它让接口变得一致、可预测、易于理解。

## 课程简介

本课程从资源建模出发，依次讲解 URL 设计、HTTP 方法与状态码、认证鉴权与安全、分页筛选、版本管理与接口文档，帮助你设计出让前端和合作方都“用得舒服”的 API。

## 学习目标

完成本课程后，你将能够：

- 用资源视角拆解业务需求并设计清晰的 URI
- 正确选择 HTTP 方法并遵循幂等性原则
- 使用恰当的状态码和统一的错误结构表达结果
- 设计基于 Token 的认证与基于角色的鉴权
- 规划 API 版本、分页、筛选与文档

## 先看一个反面例子

```http
GET /getUserById?id=1
POST /createOrder
GET /deleteCart?id=3
```

问题在于把“动作”写进了 URL，方法也随意混用。REST 风格的写法更强调资源与标准方法：

```http
GET    /api/users/1
POST   /api/orders
DELETE /api/carts/3
```

## 一个标准响应示例

```json
{
  "id": 1,
  "title": "RESTful API 设计",
  "status": "published",
  "created_at": "2026-12-24T10:00:00Z"
}
```

> 小提示：好的 API 设计文档能让调用方不看后端代码就知道怎么用。
