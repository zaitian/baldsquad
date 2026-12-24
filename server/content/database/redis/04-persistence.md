---
title: 持久化与高可用概览
summary: 了解 RDB、AOF 与混合持久化的区别，认识主从复制、哨兵与集群的基本作用。
quiz:
  - question: "下列哪种方式通过记录每条写命令来实现持久化？"
    options:
      - "AOF"
      - "RDB"
      - "LRU"
    answer: 0
    explanation: "AOF（Append Only File）追加记录写命令，重启时重放命令恢复数据；RDB 保存的是某一时刻的数据快照。"
  - question: "Redis 哨兵（Sentinel）的主要职责是什么？"
    options:
      - "监控主从节点并自动完成故障转移"
      - "负责持久化数据到磁盘"
      - "提供 SQL 查询能力"
    answer: 0
    explanation: "哨兵用于监控、通知、自动故障转移与配置提供，实现主从架构下的高可用。"
---

Redis 数据主要在内存中，持久化用于在重启后恢复数据，是缓存之外场景（如会话、计数器）必须考虑的问题。

## RDB 快照

RDB 把某一时刻的全部数据以二进制格式写入磁盘。

```bash
SAVE      # 阻塞式生成快照，生产环境慎用
BGSAVE    # 后台 fork 子进程生成快照
```

配置示例：

```yaml
save 900 1      # 900 秒内至少 1 次修改则触发快照
save 300 10
dbfilename dump.rdb
```

- 优点：文件紧凑、恢复速度快，适合备份
- 缺点：两次快照之间宕机会丢失最新数据

## AOF 日志

AOF 以追加方式记录每一条写命令。

```yaml
appendonly yes
appendfsync everysec   # always / everysec / no
```

- 优点：数据丢失窗口小（everysec 最多约 1 秒）
- 缺点：文件体积较大，恢复速度比 RDB 慢
- `BGREWRITEAOF` 可以重写压缩 AOF 文件

## 混合持久化

Redis 4.0+ 支持混合持久化：AOF 重写时前半部分以 RDB 格式写入，后半部分追加增量命令，兼顾恢复速度与数据安全。

```yaml
aof-use-rdb-preamble yes
```

## 高可用方案

| 方案 | 作用 | 说明 |
| --- | --- | --- |
| 主从复制 | 读写分离、数据冗余 | 从节点异步复制主节点数据 |
| 哨兵 Sentinel | 自动故障转移 | 监控主节点，宕机后选举新主 |
| Cluster 集群 | 水平扩展分片 | 数据按槽位分布到多节点 |

## 生产建议

- 缓存型业务可以只用 RDB 或关闭持久化，配合预热
- 存储会话、计数器等不可丢数据时开启 AOF（everysec）+ RDB
- 定期备份持久化文件到异地
- 单机部署至少配置主从 + 哨兵，避免单点故障

> 小提示：持久化文件包含业务数据，请限制访问权限并避免提交到代码仓库。
