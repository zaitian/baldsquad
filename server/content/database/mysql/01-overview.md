---
title: 课程介绍与学习目标
summary: 了解 MySQL 的特点、适用场景与连接方式，明确课程学习目标和前置知识。
quiz:
  - question: "MySQL 属于哪一类数据库？"
    options:
      - "关系型数据库"
      - "键值数据库"
      - "文档数据库"
    answer: 0
    explanation: "MySQL 是典型的关系型数据库，数据以表和行的形式组织，使用 SQL 进行查询管理。"
  - question: "登录 MySQL 命令行客户端最常用的命令是？"
    options:
      - "mysql -u root -p"
      - "mongo --user root"
      - "redis-cli -u root"
    answer: 0
    explanation: "`mysql -u 用户名 -p` 会提示输入密码并进入 MySQL 客户端。"
---

MySQL 是应用最广泛的开源关系型数据库之一，被大量用于网站、内部系统和中小型业务后台。

## 课程简介

本课程从 MySQL 的基本概念讲起，覆盖数据类型与建表、增删改查、聚合查询、索引与执行计划、事务与锁等核心主题。每个知识点都配有可直接参考的 SQL 示例。

## 学习目标

完成本课程后，你将能够：

- 根据业务选择合适的数据类型并设计主键、唯一索引与非空约束
- 熟练编写增删改查 SQL 与多表关联查询
- 使用聚合函数、分组与子查询完成统计需求
- 理解索引原理与最左前缀原则，能通过 `EXPLAIN` 初步判断查询性能
- 理解事务的 ACID 特性与常见隔离级别

## 连接与查看数据库

```sql
-- 登录后查看已有数据库与版本
SELECT VERSION();
SHOW DATABASES;

-- 创建并切换数据库
CREATE DATABASE baldsquad DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE baldsquad;
```

> 小提示：建库时推荐使用 `utf8mb4` 字符集，可以完整支持中文与 Emoji。
