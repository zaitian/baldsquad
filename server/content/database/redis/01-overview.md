---
title: 课程介绍与学习目标
summary: 了解 Redis 的特点与典型应用场景，完成安装并认识 redis-cli 的基本用法。
quiz:
  - question: "Redis 这类数据库最显著的存储特点是什么？"
    options:
      - "数据主要存储在内存中，读写速度极快"
      - "数据只能存储在磁盘文件中"
      - "只能存整数"
    answer: 0
    explanation: "Redis 是基于内存的键值数据库，支持持久化到磁盘，但主要优势在于内存级别的高性能读写。"
  - question: "Redis 默认端口号是多少？"
    options:
      - "6379"
      - "3306"
      - "27017"
    answer: 0
    explanation: "Redis 默认监听 6379 端口；3306 是 MySQL，27017 是 MongoDB。"
---

Redis（Remote Dictionary Server）是一个开源的、基于内存的键值数据库，常用于缓存、计数器、排行榜、消息队列与分布式锁等场景。

## 课程简介

本课程从 Redis 的定位与安装讲起，逐步介绍五大数据类型、过期策略与缓存常见问题、持久化与高可用，最后通过三个实战案例巩固用法。

## 学习目标

完成本课程后，你将能够：

- 说出 Redis 的典型使用场景与能力边界
- 熟练使用 String、List、Hash、Set、ZSet 的常用命令
- 为键设置合理的过期时间并处理缓存穿透、击穿、雪崩
- 了解 RDB、AOF 持久化与主从、哨兵、集群的基本概念
- 实现计数器限流、排行榜与简单的分布式锁

## 启动与连接

```bash
# Docker 方式启动一个本地 Redis
docker run -d --name redis-demo -p 6379:6379 redis:7-alpine

# 进入命令行客户端
docker exec -it redis-demo redis-cli

# 或者本机连接
redis-cli -h 127.0.0.1 -p 6379
```

常用基础命令：

```bash
PING
SET name "BaldSquad"
GET name
EXISTS name
DEL name
TYPE name
```

## 命名规范

- 使用冒号分层命名：`cache:course:javascript`、`rank:weekly:2026w52`
- 同一业务统一前缀，便于排查与批量清理
- 避免使用过长的 key 与包含空格、特殊字符的 key

> 小提示：Redis 单线程处理命令，速度快但单个命令应尽量轻量，避免使用 `KEYS *`、`FLUSHALL` 等危险操作。
