---
title: 异步编程基础
summary: 理解事件循环与协程，掌握 async/await、asyncio.gather 并区分并发与并行。
quiz:
  - question: "在 Python 异步函数中等待另一个协程，应该使用哪个关键字？"
    options:
      - "await"
      - "yield"
      - "thread"
    answer: 0
    explanation: "`await` 用于等待协程、任务或其他可等待对象完成，期间事件循环可以调度其他任务。"
  - question: "下面哪个方法可以并发运行多个协程并等待全部结果？"
    options:
      - "asyncio.gather"
      - "time.sleep"
      - "asyncio.run 只能运行一个协程，无法并发"
    answer: 0
    explanation: "`asyncio.gather`（以及 `TaskGroup`）可以并发调度多个协程并收集结果。"
---

异步编程特别适合网络请求、数据库查询、文件 IO 等“大部分时间在等待”的场景。asyncio 使用单线程事件循环 + 协程实现高并发。

## 事件循环与协程

```python run
import asyncio
import time

async def fetch(name, delay):
    print(f"开始请求 {name}")
    await asyncio.sleep(delay)
    print(f"完成请求 {name}")
    return f"{name}-result"

async def main():
    results = await asyncio.gather(
        fetch("A", 0.3),
        fetch("B", 0.2),
        fetch("C", 0.1),
    )
    print("结果:", results)

start = time.perf_counter()
asyncio.run(main())
print(f"总耗时约 {time.perf_counter() - start:.2f}s")
```

上面的三个任务总耗时约 0.3 秒，而不是 0.6 秒，因为 `await asyncio.sleep` 期间事件循环会切换执行其他协程。

## 并发与并行的区别

| 概念 | 说明 | 适用场景 |
| --- | --- | --- |
| 并发（Concurrency） | 单线程交替执行，等待时切换 | IO 密集型：网络、磁盘 |
| 并行（Parallelism） | 多核同时执行 | CPU 密集型：大量计算 |

CPU 密集任务应使用 `multiprocessing` 或 `ProcessPoolExecutor`，异步并不能加速纯计算。

## 任务与超时控制

```python run
import asyncio

async def slow():
    await asyncio.sleep(5)
    return "done"

async def main():
    task = asyncio.create_task(slow())
    try:
        await asyncio.wait_for(task, timeout=0.5)
    except asyncio.TimeoutError:
        print("任务超时，已取消")

asyncio.run(main())
```

## 常见异步库

- `aiohttp` / `httpx.AsyncClient`：异步 HTTP 请求
- `asyncpg` / `aiomysql`：异步数据库驱动
- `FastAPI`：原生支持 async 的 Web 框架

```python
import asyncio
import httpx

async def fetch_title(url: str) -> str:
    async with httpx.AsyncClient(timeout=5) as client:
        resp = await client.get(url)
        return resp.text[:100]

async def main(urls: list[str]):
    results = await asyncio.gather(*(fetch_title(u) for u in urls))
    return results
```

> 小提示：不要在协程中调用阻塞的 `time.sleep` 或同步网络库，它会卡住整个事件循环。
