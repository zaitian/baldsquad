---
title: SQL 是什么
summary: 了解数据库、SQL 的基本概念以及常见的关系型数据库分类。
quiz:
  - question: SQL 的主要用途是什么？
    options:
      - 管理关系型数据库中的数据
      - 设计网页样式
      - 编写操作系统
    answer: 0
    explanation: SQL 是结构化查询语言，用于查询和管理关系型数据库中的数据。
---

SQL（Structured Query Language，结构化查询语言）是用于管理关系型数据库的标准语言。

## 数据库与数据表

关系型数据库把数据保存在一张张二维表中。例如一张 `students` 表：

| id | name | age | class |
| --- | --- | --- | --- |
| 1 | 小明 | 18 | 一班 |
| 2 | 小红 | 19 | 二班 |

- **数据库（Database）**：存放多张表的容器。
- **表（Table）**：由行和列组成，每一行是一条记录。
- **列（Column）**：记录的一个字段。

## SQL 的分类

| 分类 | 说明 | 常见语句 |
| --- | --- | --- |
| DDL | 定义结构 | CREATE、ALTER、DROP |
| DML | 操作数据 | INSERT、UPDATE、DELETE |
| DQL | 查询数据 | SELECT |
| DCL | 权限控制 | GRANT、REVOKE |

## 创建表

```sql
CREATE TABLE students (
  id INT PRIMARY KEY AUTO_INCREMENT,
  name VARCHAR(50) NOT NULL,
  age INT,
  class VARCHAR(50)
);
```

## 插入数据

```sql
INSERT INTO students (name, age, class)
VALUES ('小明', 18, '一班'), ('小红', 19, '二班');
```

## 常见数据库

- **MySQL**：最流行的开源关系型数据库之一。
- **PostgreSQL**：功能强大的开源数据库。
- **SQLite**：轻量级嵌入式数据库，适合本地学习与小项目。
- **Oracle / SQL Server**：商业数据库。

> 提示：学习 SQL 最重要的是理解「表结构」和「查询逻辑」，多动手写查询语句效果最好。
