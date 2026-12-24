---
title: 条件过滤与排序
summary: 掌握 WHERE 条件过滤、常用运算符、ORDER BY 排序以及聚合函数。
quiz:
  - question: 要筛选年龄大于 18 的学生，WHERE 子句应该怎么写？
    options:
      - WHERE age > 18
      - WHERE age => 18
      - HAVING age > 18
    answer: 0
    explanation: WHERE 用于过滤行，比较运算符使用 >、<、= 等。
---

查询时经常需要按条件筛选数据，并对结果排序或统计。

## WHERE 条件过滤

```sql
SELECT * FROM students WHERE age > 18;

SELECT * FROM students WHERE class = '一班' AND age >= 18;

SELECT * FROM students WHERE class = '一班' OR class = '二班';
```

## 常用运算符

| 运算符 | 含义 | 示例 |
| --- | --- | --- |
| `=`、`!=` | 等于、不等于 | `age = 18` |
| `>`、`<`、`>=`、`<=` | 比较大小 | `age > 18` |
| `BETWEEN` | 范围 | `age BETWEEN 18 AND 20` |
| `IN` | 在列表中 | `class IN ('一班', '二班')` |
| `LIKE` | 模糊匹配 | `name LIKE '小%'` |
| `IS NULL` | 是否为空 | `age IS NULL` |

## 模糊查询 LIKE

- `%`：匹配任意多个字符。
- `_`：匹配单个字符。

```sql
SELECT * FROM students WHERE name LIKE '小%';
SELECT * FROM students WHERE name LIKE '_明';
```

## ORDER BY 排序

- `ASC`：升序（默认）。
- `DESC`：降序。

```sql
SELECT * FROM students ORDER BY age DESC;

SELECT * FROM students ORDER BY class ASC, age DESC;
```

## 聚合函数与分组

常用聚合函数：`COUNT`、`SUM`、`AVG`、`MAX`、`MIN`。

```sql
SELECT COUNT(*) AS total FROM students;

SELECT class, AVG(age) AS avg_age
FROM students
GROUP BY class;
```

分组后的筛选需要使用 `HAVING`：

```sql
SELECT class, COUNT(*) AS total
FROM students
GROUP BY class
HAVING COUNT(*) > 1;
```

> 注意：`WHERE` 在分组前过滤行，`HAVING` 在分组后过滤分组，二者不要混用。
