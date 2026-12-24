---
title: 多表连接
summary: 理解表关系与 JOIN 查询，掌握 INNER JOIN、LEFT JOIN 的使用场景。
quiz:
  - question: 左连接使用哪个关键字？
    options:
      - INNER JOIN
      - LEFT JOIN
      - CROSS JOIN
    answer: 1
    explanation: LEFT JOIN 保留左表所有记录，右表没有匹配时补 NULL。
---

实际数据库通常由多张相关联的表组成，通过 JOIN 可以一次查询出关联数据。

## 表关系示例

假设有两个表：

```sql
CREATE TABLE classes (
  id INT PRIMARY KEY,
  name VARCHAR(50)
);

CREATE TABLE students (
  id INT PRIMARY KEY,
  name VARCHAR(50),
  class_id INT
);
```

`students.class_id` 关联 `classes.id`，这是一个典型的「一对多」关系。

## INNER JOIN 内连接

只返回两张表中都能匹配上的记录：

```sql
SELECT students.name AS student_name, classes.name AS class_name
FROM students
INNER JOIN classes ON students.class_id = classes.id;
```

## LEFT JOIN 左连接

保留左表的所有记录，右表没有匹配时对应字段为 NULL：

```sql
SELECT students.name AS student_name, classes.name AS class_name
FROM students
LEFT JOIN classes ON students.class_id = classes.id;
```

## 给表起别名

表名较长时可以使用别名，让查询更简洁：

```sql
SELECT s.name, c.name AS class_name
FROM students AS s
LEFT JOIN classes AS c ON s.class_id = c.id
WHERE s.name LIKE '小%';
```

## 连接类型对比

| 类型 | 说明 |
| --- | --- |
| INNER JOIN | 只返回两表匹配的记录 |
| LEFT JOIN | 保留左表全部记录 |
| RIGHT JOIN | 保留右表全部记录 |
| FULL JOIN | 保留两表全部记录（MySQL 不直接支持） |

> 恭喜你完成了 SQL 入门教程！建议继续学习子查询、索引与事务，进一步提升数据库能力。
