---
title: 查询、聚合与分组
summary: 掌握条件过滤、排序分页、聚合函数、分组统计与常见子查询写法。
quiz:
  - question: "想筛选出每门课程章节数大于 5 的课程，分组后应该使用哪个关键字？"
    options:
      - "HAVING"
      - "WHERE"
      - "ORDER BY"
    answer: 0
    explanation: "WHERE 在分组前过滤原始行，HAVING 用于对 GROUP BY 之后的分组结果进行过滤。"
  - question: "统计表中记录总数的聚合函数是？"
    options:
      - "COUNT(*)"
      - "SUM(*)"
      - "TOTAL(*)"
    answer: 0
    explanation: "`COUNT(*)` 统计行数；SUM 用于数值求和，不能写成 SUM(*)。"
---

## 基础查询

```sql
SELECT id, title, status
FROM courses
WHERE status = 'published' AND sort <= 10
ORDER BY sort ASC, id DESC
LIMIT 10 OFFSET 0;
```

- `WHERE` 过滤行、`ORDER BY` 排序、`LIMIT ... OFFSET ...` 分页
- 查询指定字段而不是 `SELECT *`，可以减少网络传输与内存占用

## 聚合函数

```sql
SELECT
  COUNT(*) AS total,
  MIN(sort) AS min_sort,
  MAX(sort) AS max_sort,
  AVG(sort) AS avg_sort
FROM courses;
```

| 函数 | 说明 |
| --- | --- |
| `COUNT(*)` | 统计行数 |
| `SUM(col)` | 求和 |
| `AVG(col)` | 平均值 |
| `MAX(col)` / `MIN(col)` | 最大值 / 最小值 |

## 分组统计

```sql
SELECT status, COUNT(*) AS course_count
FROM courses
GROUP BY status;

SELECT category_id, COUNT(*) AS chapter_count
FROM chapters
GROUP BY category_id
HAVING COUNT(*) > 5
ORDER BY chapter_count DESC;
```

> 规则：SELECT 中出现的非聚合列必须出现在 GROUP BY 中，否则结果不可预期。

## 关联查询

```sql
-- 查询每个分类下的课程数量
SELECT c.name AS category_name, COUNT(co.id) AS course_count
FROM categories c
LEFT JOIN courses co ON co.category_id = c.id
GROUP BY c.id, c.name
ORDER BY course_count DESC;
```

- `INNER JOIN`：只返回两表都匹配的记录
- `LEFT JOIN`：返回左表全部记录，右表无匹配时为 NULL

## 子查询与 EXISTS

```sql
-- 找出有已发布课程的分类
SELECT id, name
FROM categories
WHERE id IN (SELECT category_id FROM courses WHERE status = 'published');

-- 找出没有章节的课程
SELECT id, title
FROM courses co
WHERE NOT EXISTS (SELECT 1 FROM chapters ch WHERE ch.course_id = co.id);
```

## LIKE 模糊查询

```sql
SELECT id, title FROM courses WHERE title LIKE '%MySQL%';
```

`%` 匹配任意字符，`_` 匹配单个字符。以通配符开头的 `LIKE '%xxx'` 通常无法使用索引，数据量大时建议改用全文检索。

> 小提示：写复杂查询时，先拆解成简单查询验证结果，再逐步组合。
