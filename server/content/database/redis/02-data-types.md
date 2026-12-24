---
title: 五大数据类型与常用命令
summary: 掌握 String、List、Hash、Set、ZSet 的常用命令与典型应用场景。
quiz:
  - question: "需要存储有序排行榜（按分数排序），应该选择哪种数据类型？"
    options:
      - "ZSet（有序集合）"
      - "Set（无序集合）"
      - "List"
    answer: 0
    explanation: "ZSet 为每个成员关联一个分数，可按分数自动排序，非常适合排行榜。"
  - question: "下列哪条命令给已存在的键设置 60 秒后自动过期？"
    options:
      - "EXPIRE key 60"
      - "TTL key 60"
      - "DEL key 60"
    answer: 0
    explanation: "`EXPIRE key 秒数` 设置过期时间；TTL 用于查看剩余时间，DEL 删除键。"
---

## String（字符串）

最基础的类型，值可以是字符串、数字、JSON 等。

```bash
SET user:1:name "小明"
GET user:1:name

SET views:home 0
INCR views:home
INCRBY views:home 5
GET views:home

SETEX cache:course:1 300 "json-data"
```

典型场景：缓存对象、计数器、分布式 ID、限流。

## List（列表）

有序、可重复，支持从两端快速插入和弹出。

```bash
LPUSH queue:emails "mail1"
RPUSH queue:emails "mail2"
LRANGE queue:emails 0 -1
LPOP queue:emails
LLEN queue:emails
```

典型场景：消息队列、最新动态列表、时间线。

## Hash（哈希）

把多个字段存进同一个键，适合表示对象。

```bash
HSET course:1 title "Redis 入门" level "beginner" lessons 5
HGET course:1 title
HGETALL course:1
HINCRBY course:1 lessons 1
```

典型场景：对象字段频繁局部更新，如购物车、用户属性。

## Set（集合）

无序、去重，支持交集、并集、差集。

```bash
SADD tags:python "后端" "脚本" "数据库"
SMEMBERS tags:python
SISMEMBER tags:python "脚本"

SADD tags:go "后端" "并发"
SINTER tags:python tags:go
```

典型场景：标签、去重统计、共同好友。

## ZSet（有序集合）

每个成员带一个分数（score），按分数自动排序。

```bash
ZADD rank:week 98 "小明" 87 "小红" 95 "小刚"
ZREVRANGE rank:week 0 -1 WITHSCORES
ZSCORE rank:week "小明"
ZREVRANK rank:week "小明"
ZINCRBY rank:week 3 "小明"
```

典型场景：排行榜、优先级队列、延时任务。

## 数据类型速查表

| 类型 | 特点 | 典型场景 |
| --- | --- | --- |
| String | 简单键值、支持自增 | 缓存、计数器 |
| List | 双向链表/列表 | 队列、动态列表 |
| Hash | 字段化对象 | 购物车、产品信息 |
| Set | 无序去重、集合运算 | 标签、去重 |
| ZSet | 带分数排序 | 排行榜、延时队列 |

> 小提示：设计键结构时，先想清楚“读多还是写多、是否需要排序或去重”，再选择最合适的数据类型。
