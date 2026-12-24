---
title: 索引与执行计划
summary: 理解索引的作用与 B+ 树原理，掌握联合索引最左前缀原则，并用 EXPLAIN 分析查询。
quiz:
  - question: "联合索引 `(status, sort)` 在下列哪个查询中无法有效利用？"
    options:
      - "WHERE sort = 1"
      - "WHERE status = 'published' AND sort = 1"
      - "WHERE status = 'published'"
    answer: 0
    explanation: "联合索引遵循最左前缀原则，条件中没有使用最左侧的 status 列时无法有效利用该索引。"
  - question: "在 EXPLAIN 结果中，哪一列表示 MySQL 预估需要扫描的行数？"
    options:
      - "rows"
      - "id"
      - "filtered"
    answer: 0
    explanation: "`rows` 是优化器预估要检查的行数，数值越小通常越好；`type` 表示访问类型。"
---

## 为什么需要索引

没有索引时，查询需要逐行扫描整张表（全表扫描）。索引就像书的目录，可以让数据库快速定位目标数据。

MySQL InnoDB 使用 B+ 树组织索引：

- 主键索引（聚簇索引）：叶子节点存放完整行数据
- 二级索引：叶子节点存放索引列 + 主键值，查询其他列时需要“回表”

## 创建与查看索引

```sql
CREATE INDEX idx_chapters_course_sort ON chapters (course_id, sort);
CREATE UNIQUE INDEX uk_users_username ON users (username);

SHOW INDEX FROM chapters;
```

## 最左前缀原则

对联合索引 `(category_id, status, sort)`：

| 查询条件 | 是否命中索引 |
| --- | --- |
| `category_id = 1` | 是 |
| `category_id = 1 AND status = 'draft'` | 是 |
| `status = 'draft'` | 否（缺少最左列） |
| `category_id = 1 AND sort = 1` | 部分使用（只用 category_id） |

因此，联合索引的列顺序要按“等值条件在前、范围/排序条件在后”的原则设计。

## 使用 EXPLAIN 分析

```sql
EXPLAIN SELECT id, title FROM courses WHERE status = 'published' ORDER BY sort LIMIT 10;
```

重点关注：

- `type`：`const` > `eq_ref` > `ref` > `range` > `index` > `ALL`，出现 `ALL` 表示全表扫描
- `key`：实际使用的索引名，`NULL` 表示未使用索引
- `rows`：预估扫描行数
- `Extra`：`Using index` 表示覆盖索引，`Using filesort` / `Using temporary` 通常需要优化

## 常见索引失效场景

- 对索引列做函数或运算：`WHERE DATE(created_at) = '2026-12-24'`
- 前导模糊查询：`LIKE '%keyword'`
- 隐式类型转换：字符串列传入数字
- 使用 `OR` 连接非索引列

```sql
-- 推荐改写为范围查询，命中 created_at 索引
WHERE created_at >= '2026-12-24 00:00:00' AND created_at < '2026-12-25 00:00:00'
```

## 索引使用建议

- 为高频查询条件和排序字段建立合适的联合索引
- 索引不是越多越好，每个索引都会增加写入成本与存储空间
- 避免在低选择性列（如只有两三个取值的状态列）上单独建索引，可作为联合索引的一部分

> 小提示：优化慢查询前先执行 `EXPLAIN`，用数据说话，不要凭感觉加索引。
