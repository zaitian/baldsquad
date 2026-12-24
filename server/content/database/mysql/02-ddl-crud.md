---
title: 建表与增删改
summary: 掌握常用数据类型、建表约束以及 INSERT、UPDATE、DELETE 的正确写法。
quiz:
  - question: "存储金额这类精确小数，应优先选择哪种数据类型？"
    options:
      - "DECIMAL(10, 2)"
      - "FLOAT"
      - "VARCHAR(20)"
    answer: 0
    explanation: "DECIMAL 以字符串形式保存精确小数，避免浮点误差；FLOAT / DOUBLE 适合科学计算。"
  - question: "执行 UPDATE 语句时忘记写 WHERE 条件会发生什么？"
    options:
      - "表中所有行都会被更新"
      - "语法报错，不会执行"
      - "只更新第一行"
    answer: 0
    explanation: "没有 WHERE 的 UPDATE 会作用于全表，生产环境操作前务必先确认条件。"
---

## 常用数据类型

| 类型 | 场景 | 说明 |
| --- | --- | --- |
| `INT` / `BIGINT` | 主键、数量 | `BIGINT UNSIGNED` 可存更大范围 |
| `VARCHAR(n)` | 标题、短文本 | 变长字符串，n 为最大字符数 |
| `TEXT` | 文章正文 | 适合大段文本，注意避免过大影响查询 |
| `DECIMAL(m,d)` | 金额 | 精确小数，如 `DECIMAL(10,2)` |
| `DATETIME` / `TIMESTAMP` | 时间 | TIMESTAMP 支持时区转换，范围较小 |
| `TINYINT` | 布尔/状态 | 常用 0/1 或小范围枚举 |

## 创建表

```sql
CREATE TABLE courses (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  title VARCHAR(200) NOT NULL,
  slug VARCHAR(120) NOT NULL,
  summary VARCHAR(500) DEFAULT '',
  sort INT NOT NULL DEFAULT 0,
  status VARCHAR(16) NOT NULL DEFAULT 'published',
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  UNIQUE KEY uk_courses_slug (slug),
  KEY idx_courses_status_sort (status, sort)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
```

## 插入数据

```sql
INSERT INTO courses (title, slug, summary, sort)
VALUES ('MySQL 基础', 'mysql', '从建表到事务', 2);

-- 批量插入
INSERT INTO courses (title, slug, sort) VALUES
  ('Redis 入门', 'redis', 3),
  ('Git 入门', 'git', 1);
```

## 更新与删除

```sql
UPDATE courses SET summary = '更新后的简介', status = 'draft' WHERE slug = 'mysql';
DELETE FROM courses WHERE id = 5;
```

- 修改前先用同样的 `WHERE` 条件 `SELECT` 确认影响范围
- 生产环境建议开启事务或先备份，避免误操作
- 逻辑删除可用 `status` 或 `deleted_at` 字段代替物理删除

> 小提示：表名、字段名统一小写下划线命名，主键一律使用 `id`，便于 ORM 与团队协作。
