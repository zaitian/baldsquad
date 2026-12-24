---
title: 查询数据：SELECT
summary: 学习 SELECT 基础语法，查询全部列、指定列、起别名以及去重。
quiz:
  - question: 查询表中所有列，可以使用哪个写法？
    options:
      - SELECT ALL
      - SELECT *
      - SELECT 1
    answer: 1
    explanation: SELECT * 表示查询表中的所有列。
---

`SELECT` 是 SQL 中最常用的查询语句，用于从表中检索数据。

## 基础语法

```sql
SELECT 列名1, 列名2 FROM 表名;
```

## 查询全部列

```sql
SELECT * FROM students;
```

## 查询指定列

实际开发中建议明确写出需要的列，而不是使用 `*`：

```sql
SELECT name, age FROM students;
```

## 给列起别名

使用 `AS` 可以给列起别名，结果集更易读：

```sql
SELECT name AS student_name, age AS student_age FROM students;
```

`AS` 也可以省略：`SELECT name student_name FROM students;`。

## 去重查询

使用 `DISTINCT` 去除重复行：

```sql
SELECT DISTINCT class FROM students;
```

## 限制返回行数

使用 `LIMIT` 限制查询结果数量：

```sql
SELECT * FROM students LIMIT 5;
```

分页查询可以配合 `OFFSET`：

```sql
-- 跳过前 10 条，取 5 条
SELECT * FROM students LIMIT 5 OFFSET 10;
```

> 提示：`LIMIT` 和 `OFFSET` 的写法在 MySQL、PostgreSQL、SQLite 中基本一致，Oracle 中需要使用 `ROWNUM` 或 `FETCH FIRST`。
