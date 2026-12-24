---
title: HTTP 方法与状态码
summary: 掌握各 HTTP 方法的语义与幂等性，熟练使用常见成功与错误状态码。
quiz:
  - question: "更新资源的部分字段（只传需要修改的字段），应优先使用哪个方法？"
    options:
      - "PATCH"
      - "PUT"
      - "POST"
    answer: 0
    explanation: "PUT 用于全量替换资源，PATCH 用于局部更新；两者在规范上都是幂等的。"
  - question: "创建资源成功后，推荐返回哪个状态码？"
    options:
      - "201 Created"
      - "200 OK 且无任何说明"
      - "302 Found"
    answer: 0
    explanation: "201 Created 表示新资源已创建，通常还会在 Location 响应头中返回新资源地址。"
---

## 常用方法语义

| 方法 | 语义 | 幂等 | 示例 |
| --- | --- | --- | --- |
| `GET` | 查询资源 | 是 | `GET /api/courses/1` |
| `POST` | 创建资源 / 执行动作 | 否 | `POST /api/courses` |
| `PUT` | 全量更新资源 | 是 | `PUT /api/courses/1` |
| `PATCH` | 局部更新资源 | 是 | `PATCH /api/courses/1` |
| `DELETE` | 删除资源 | 是 | `DELETE /api/courses/1` |

**幂等**指同一请求执行一次和执行多次，对服务器状态的影响相同，这对重试与网络抖动场景很重要。

## 状态码速查

| 状态码 | 含义 | 使用场景 |
| --- | --- | --- |
| `200 OK` | 成功 | 查询、更新成功 |
| `201 Created` | 已创建 | POST 创建资源成功 |
| `204 No Content` | 成功但无返回体 | DELETE 成功 |
| `400 Bad Request` | 请求格式或参数错误 | JSON 解析失败、字段校验失败 |
| `401 Unauthorized` | 未认证或凭证失效 | 未登录、Token 过期 |
| `403 Forbidden` | 已认证但无权限 | 普通用户访问管理接口 |
| `404 Not Found` | 资源不存在 | 章节或课程不存在 |
| `409 Conflict` | 冲突 | 用户名 / Slug 重复 |
| `422 Unprocessable Entity` | 语义校验失败 | 业务规则不满足 |
| `429 Too Many Requests` | 请求过于频繁 | 触发限流 |
| `500 Internal Server Error` | 服务器内部错误 | 未捕获异常 |

## 错误响应结构

```json
{
  "error": "课程 Slug 已存在",
  "code": "COURSE_SLUG_CONFLICT",
  "request_id": "8e3aa42dc2841007"
}
```

统一错误结构能让前端统一处理提示，`request_id` 便于快速定位日志。

## 请求示例

```http
POST /api/courses HTTP/1.1
Host: example.com
Content-Type: application/json
Authorization: Bearer <token>

{
  "title": "RESTful API 设计",
  "slug": "restful-api",
  "category_id": 2
}
```

```http
HTTP/1.1 201 Created
Location: /api/courses/12
Content-Type: application/json

{
  "id": 12,
  "title": "RESTful API 设计",
  "slug": "restful-api"
}
```

> 小提示：不要所有错误都返回 200 再在响应体里写 `success: false`，正确使用状态码能更好地被网关、监控与客户端处理。
