---
title: 认证、鉴权与安全
summary: 学习 Token 认证流程、JWT 结构、RBAC 权限模型以及接口安全的常见防线。
quiz:
  - question: "JWT 由哪三部分组成？"
    options:
      - "Header、Payload、Signature"
      - "Username、Password、Salt"
      - "Method、URL、Body"
    answer: 0
    explanation: "JWT 由头部、载荷签名三部分组成，通过 base64url 编码并用密钥签名防止篡改。"
  - question: "HTTP 401 与 403 的区别是？"
    options:
      - "401 表示未认证，403 表示已认证但无权限"
      - "401 表示无权限，403 表示未认证"
      - "二者完全等价"
    answer: 0
    explanation: "401 Unauthorized 表示需要先登录或凭证无效；403 Forbidden 表示身份已知但当前角色不允许访问。"
---

## 认证流程概览

1. 用户提交账号密码到登录接口
2. 服务端校验通过后签发 Token
3. 客户端在后续请求头携带 `Authorization: Bearer <token>`
4. 服务端中间件校验 Token 并识别用户身份

```http
POST /api/auth/login
Content-Type: application/json

{"account": "alice", "password": "secret"}

---
HTTP/1.1 200 OK

{
  "token": "eyJhbGciOiJIUzI1NiIs...",
  "user": {"id": 1, "username": "alice", "role": "student"}
}
```

## JWT 结构与校验要点

JWT 由三部分组成：`Header.Payload.Signature`。

```json
{
  "alg": "HS256",
  "typ": "JWT"
}
```

```json
{
  "uid": 1,
  "username": "alice",
  "role": "student",
  "ver": 1,
  "exp": 1767225600
}
```

安全要点：

- 签名密钥必须足够长且不入库，生产环境通过环境变量注入
- 设置合理的过期时间（如 7 天），敏感操作可配合短期 Token 或刷新机制
- 服务端校验用户状态与 `token_version`，退出登录、改密后可使旧 Token 失效
- Payload 只放必要信息，不要放密码等敏感数据

## 鉴权模型（RBAC）

```http
# 学生可以访问自己的学习数据
GET /api/me/learning

# 管理员才能访问管理接口，普通用户返回 403
GET /api/admin/users
```

| 角色 | 权限示例 |
| --- | --- |
| `student` | 浏览课程、评论、记录笔记、提交测验 |
| `admin` | 内容管理、评论审核、用户管理、系统统计 |

## 接口常见防护

- **HTTPS**：所有 Token 与密码必须通过 HTTPS 传输
- **登录限流**：按 IP + 账号限制失败次数，防止暴力破解
- **输入校验**：服务端校验长度、类型与危险内容，永远不要信任客户端
- **越权检查**：每次访问资源都校验归属关系（例如只能修改自己的评论）
- **敏感信息脱敏**：响应中不返回密码哈希、密钥等字段
- **审计日志**：管理端写操作记录操作人、方法、路径、IP

> 小提示：Token 建议存放在 `HttpOnly` Cookie 中降低 XSS 窃取风险，或使用内存 + 刷新机制降低泄露影响。
