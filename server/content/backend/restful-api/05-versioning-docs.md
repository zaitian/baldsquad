---
title: 版本管理、分页筛选与接口文档
summary: 学习 API 版本策略、分页与筛选参数约定、幂等设计及使用 OpenAPI 维护接口文档。
quiz:
  - question: "下列哪种做法适合做 API 版本管理？"
    options:
      - "在 URL 前缀中加版本号，如 /api/v1/courses"
      - "每次接口改动都直接覆盖旧接口"
      - "用是否登录来区分版本"
    answer: 0
    explanation: "URL 前缀 `/api/v1/`、请求头或媒体类型方式都能表达版本；URL 前缀简单直观，最常用。"
  - question: "常见分页接口返回中，除了 items 之外通常还需要哪些字段？"
    options:
      - "total、page、page_size"
      - "password、token"
      - "sql、dsn"
    answer: 0
    explanation: "返回总数与当前页码、每页数量，前端才能正确展示分页器。"
---

## API 版本策略

```http
GET /api/v1/courses
GET /api/v2/courses
```

| 策略 | 示例 | 特点 |
| --- | --- | --- |
| URL 前缀 | `/api/v1/courses` | 简单直观、便于网关路由与监控 |
| 请求头 | `Accept: application/vnd.demo.v2+json` | URL 干净，但调试不便 |
| 查询参数 | `/api/courses?version=2` | 容易遗漏，不作为首选 |

版本号用于**不兼容变更**（删除字段、修改语义），新增字段属于兼容变更，可在原版本中平滑添加。

## 分页与排序

```http
GET /api/v1/courses?page=2&page_size=12&sort=-created_at
```

```json
{
  "items": [
    {"id": 12, "title": "RESTful API 设计"}
  ],
  "total": 35,
  "page": 2,
  "page_size": 12
}
```

- 限制 `page_size` 上限（如 100），防止一次拉取过多数据
- 大数据量场景可使用游标分页：`?cursor=xxx&limit=20`
- 排序字段采用白名单校验，避免拼接到 SQL 中

## 筛选与搜索

```http
GET /api/v1/courses?category=frontend&level=beginner&keyword=vue
```

约定：

- 布尔/状态类筛选使用明确枚举值：`status=published`
- 关键字搜索统一使用 `keyword` 或 `q`
- 多值筛选可用逗号分隔：`level=beginner,intermediate`

## 幂等与重试

对于创建订单等不能重复的 POST 接口，可要求客户端携带幂等键：

```http
POST /api/v1/orders
Idempotency-Key: 7f1c2a9e-...

{
  "items": [{"course_id": 1, "quantity": 1}]
}
```

服务端记录已处理的幂等键，同一键重复请求时返回第一次的结果，避免网络重试产生重复订单。

## 接口文档与协作

使用 OpenAPI（Swagger）描述接口，可自动生成文档与调试页面：

```yaml
openapi: 3.0.3
info:
  title: BaldSquad API
  version: 1.0.0
paths:
  /api/v1/courses:
    get:
      summary: 课程列表
      responses:
        "200":
          description: 成功
```

实践建议：

- 文档随代码维护，接口变更同步更新
- 为每个错误码写明触发条件与处理建议
- 提供请求 / 响应示例，前后端先评审契约再开发

> 恭喜你完成 RESTful API 设计课程！试着为你自己的项目写一份简洁的 API 文档吧。
