---
title: 事务、隔离级别与锁
summary: 理解事务的 ACID 特性、常见隔离级别与并发问题，并了解 InnoDB 锁的基础知识。
quiz:
  - question: "事务的 ACID 中，字母 I 代表什么？"
    options:
      - "隔离性（Isolation）"
      - "幂等性（Idempotency）"
      - "索引（Index）"
    answer: 0
    explanation: "ACID 分别代表原子性 Atomicity、一致性 Consistency、隔离性 Isolation、持久性 Durability。"
  - question: "“同一事务中两次查询同一行，结果不同”的现象称为？"
    options:
      - "不可重复读"
      - "脏读"
      - "幻读"
    answer: 0
    explanation: "不可重复读指同一事务内读取到其他事务已提交的更新；脏读是读到未提交数据；幻读是范围查询行数变化。"
---

## 事务基础

事务是一组要么全部成功、要么全部回滚的数据库操作，最典型的是“扣库存 + 创建订单”。

```sql
START TRANSACTION;

UPDATE accounts SET balance = balance - 100 WHERE id = 1;
UPDATE accounts SET balance = balance + 100 WHERE id = 2;

COMMIT;
-- 如果中途出错：
-- ROLLBACK;
```

ACID 特性：

| 特性 | 含义 |
| --- | --- |
| 原子性（Atomicity） | 事务内操作不可分割，要么全成功要么全回滚 |
| 一致性（Consistency） | 事务前后数据满足业务约束 |
| 隔离性（Isolation） | 并发事务之间互不干扰 |
| 持久性（Durability） | 提交后数据不会因故障丢失 |

## 隔离级别

| 隔离级别 | 脏读 | 不可重复读 | 幻读 |
| --- | --- | --- | --- |
| READ UNCOMMITTED | 可能 | 可能 | 可能 |
| READ COMMITTED | 不会 | 可能 | 可能 |
| REPEATABLE READ（MySQL 默认） | 不会 | 不会 | InnoDB 大部分场景不会 |
| SERIALIZABLE | 不会 | 不会 | 不会 |

```sql
-- 查看当前隔离级别
SELECT @@transaction_isolation;
-- 会话级设置
SET SESSION TRANSACTION ISOLATION LEVEL READ COMMITTED;
```

## 锁的基本概念

- **行锁**：InnoDB 默认按索引加行锁，更新条件未走索引时可能升级为锁全表记录
- **共享锁 / 排他锁**：`SELECT ... LOCK IN SHARE MODE`、`SELECT ... FOR UPDATE`
- **间隙锁**：阻止其他事务在范围内插入数据，用于防止幻读

## 避免死锁

```sql
-- 事务 A：先更新 id=1，再更新 id=2
-- 事务 B：先更新 id=2，再更新 id=1
-- 两者互相等待，形成死锁
```

实践建议：

1. 多个事务按固定顺序访问资源（例如按 ID 升序加锁）
2. 尽量缩短事务时间，把查询、校验放到事务外
3. 为更新条件建立索引，避免锁范围扩大
4. 发生死锁时数据库会回滚其中一个事务，应用层应捕获后重试

## 实践建议

- 保持事务“短而小”，避免在事务中进行网络请求
- 金额等关键数据使用 `SELECT ... FOR UPDATE` 或乐观锁版本号控制并发
- 事务中避免隐式提交语句（如某些 DDL 会隐式提交事务）

> 恭喜你完成 MySQL 基础课程！建议继续学习 Redis，了解缓存与高并发场景的数据处理。
