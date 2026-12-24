---
title: 资源与 URL 设计
summary: 掌握资源命名、层级关系、复数形式与查询参数的使用边界，写出语义清晰的 URL。
quiz:
  - question: "下列哪个 URL 更符合 REST 风格？"
    options:
      - "GET /api/courses/1/chapters"
      - "GET /api/getChapters?courseId=1"
      - "GET /api/course-chapter-list/1"
    answer: 0
    explanation: "资源层级用 `/` 表示，复数名词表示集合，`/courses/1/chapters` 清晰表达“某课程下的章节集合”。"
  - question: "关于 URL 中的大小写与分隔符，推荐做法是？"
    options:
      - "使用小写字母与短横线（kebab-case）"
      - "使用大写字母与下划线"
      - "大小写随意混用"
    answer: 0
    explanation: "URL 路径大小写敏感，统一使用小写 + 短横线（如 `course-categories`）可避免歧义。"
---

## 资源建模

先找名词，再定操作：

| 业务 | 资源 | 集合 URL | 单个资源 URL |
| --- | --- | --- | --- |
| 文章管理 | 文章 | `/articles` | `/articles/{id}` |
| 评论管理 | 评论 | `/articles/{id}/comments` | `/comments/{id}` |
| 课程学习 | 章节 | `/courses/{slug}/chapters` | `/courses/{slug}/chapters/{slug}` |

## URL 设计规范

- 资源使用**复数名词**：`/courses`、`/users`、`/orders`
- 使用**嵌套**表达从属关系：`/courses/1/chapters`
- 使用**查询参数**表达筛选、排序、分页、关键字：`/courses?category=frontend&page=2`
- URL 中避免出现动词，动作由 HTTP 方法表达
- 编码规则：统一小写、使用短横线分隔单词，不包含文件扩展名

```http
# 推荐
GET /api/courses?level=beginner&page=1&page_size=12
GET /api/courses/javascript/chapters/variables
POST /api/courses/1/chapters

# 不推荐
GET /api/getCourseList?level=beginner
POST /api/createChapter?courseId=1
```

## 嵌套的深度控制

嵌套一般不超过两层。如果资源可以独立存在，就给它一个顶级 URL：

```http
# 评论既可以通过文章访问，也可以独立操作
GET    /api/articles/1/comments
DELETE /api/comments/10
```

## 命名一致性

| 场景 | 推荐 | 避免 |
| --- | --- | --- |
| 集合 | `users` | `userList` |
| 多词资源 | `reading-paths` | `readingPaths` |
| 状态值 | `draft` / `published` | `0` / `1` |
| ID | 数字或不可枚举 UUID | 自增且可枚举的敏感 ID |

> 小提示：设计新接口前，先写出资源表与方法清单，再对照本课规范检查一遍。
