---
title: 实战：计数器、排行榜与分布式锁
summary: 通过常见业务案例掌握 Redis 的综合用法：接口限流、排行榜、分布式锁与缓存一致性。
quiz:
  - question: "实现分布式锁时，`SET lock:order:1 value NX PX 10000` 中 NX 的作用是？"
    options:
      - "仅当键不存在时才设置成功"
      - "设置过期时间为 10 秒"
      - "强制覆盖已有值"
    answer: 0
    explanation: "`NX`（Not eXists）保证只有一个客户端能抢到锁，`PX 10000` 设置 10 秒自动过期防止死锁。"
  - question: "用 Redis 做接口限流计数时，第一次 INCR 后通常需要执行什么命令？"
    options:
      - "EXPIRE 设置过期时间"
      - "DEL 删除计数"
      - "LPOP 弹出元素"
    answer: 0
    explanation: "首次计数时需要 EXPIRE 设置窗口过期时间，否则计数键会永久存在。"
---

## 案例一：接口限流计数器

限制同一用户每分钟最多请求 100 次：

```bash
INCR rate:user:42:202612241300
EXPIRE rate:user:42:202612241300 60
```

伪代码：

```python
def allow_request(uid: str, limit: int = 100) -> bool:
    key = f"rate:user:{uid}:{current_minute()}"
    count = redis.incr(key)
    if count == 1:
        redis.expire(key, 60)
    return count <= limit
```

要点：先自增再判断，首次自增后设置过期时间；也可以用 Lua 脚本把两步合并保证原子性。

## 案例二：实时排行榜

```bash
ZADD rank:week 98 "小明" 87 "小红" 95 "小刚"
ZREVRANGE rank:week 0 9 WITHSCORES
ZREVRANK rank:week "小明"
ZINCRBY rank:week 3 "小明"
```

- 分数用整数或浮点数均可
- 相同分数可以再拼接用户 ID 保证排序稳定
- 周期排行榜可以使用不同 key（如 `rank:week:2026w52`）配合过期时间

## 案例三：分布式锁

```bash
# 加锁：NX 保证互斥，PX 设置自动过期防止死锁
SET lock:order:1001 3f2a9c NX PX 10000

# 释放锁：使用 Lua 保证“校验持有者 + 删除”原子执行
```

释放锁脚本：

```lua
if redis.call("GET", KEYS[1]) == ARGV[1] then
  return redis.call("DEL", KEYS[1])
else
  return 0
end
```

```bash
EVAL "if redis.call('GET', KEYS[1]) == ARGV[1] then return redis.call('DEL', KEYS[1]) else return 0 end" 1 lock:order:1001 3f2a9c
```

分布式锁实践要点：

- 锁值使用随机唯一标识，释放时校验持有者，避免误删他人锁
- 设置合理的过期时间，并评估业务执行时长
- 对一致性要求极高的场景可使用 Redlock 或基于数据库/etcd 的锁

## 缓存一致性实践

以课程详情缓存为例：

```
读取：GET cache:course:${id} → 未命中则查数据库并 SETEX 300
更新：先更新数据库 → DEL cache:course:${id}
```

高并发写场景可以：
- 删除缓存后延迟再删一次（延迟双删）
- 给缓存设置较短过期时间，作为最终一致兜底
- 使用消息队列异步刷新缓存

> 恭喜你完成 Redis 入门课程！建议动手把缓存接入自己的项目，并用压测观察命中率变化。
