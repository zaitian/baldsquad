---
title: 数据卷、网络与最佳实践
summary: 掌握数据卷与绑定挂载、自定义网络，并了解镜像与容器在生产环境的最佳实践。
quiz:
  - question: "容器删除后数据仍然需要保留，应该把数据存放在哪里？"
    options:
      - "数据卷或绑定挂载的宿主机目录"
      - "容器的临时文件系统"
      - "镜像层中"
    answer: 0
    explanation: "容器可写层随容器删除而消失，持久数据应放在卷（volume）或绑定挂载（bind mount）中。"
  - question: "下列哪项属于容器镜像构建的最佳实践？"
    options:
      - "固定镜像标签版本并使用多阶段构建精简体积"
      - "所有服务都使用 latest 标签"
      - "把密钥写入 Dockerfile 的 ENV"
    answer: 0
    explanation: "固定版本标签保证可复现，多阶段构建减小体积；密钥应通过环境变量或 Secret 注入，绝不能写入镜像。"
---

## 数据卷与绑定挂载

```bash
# 命名卷：由 Docker 管理，适合数据库数据
docker volume create app-data
docker run -d --name db -v app-data:/var/lib/postgresql/data postgres:16-alpine

# 绑定挂载：直接映射宿主机目录，开发时常用
docker run -d --name web -v /opt/app/content:/app/content:ro nginx:1.27-alpine

docker volume ls
docker volume inspect app-data
```

| 方式 | 写法 | 适用场景 |
| --- | --- | --- |
| 命名卷 | `app-data:/data` | 数据库、需要由 Docker 管理的数据 |
| 绑定挂载 | `/host/path:/container/path` | 配置文件、源码热更新、内容目录 |
| 临时目录 | `--tmpfs /tmp` | 临时缓存，不落盘 |

## 自定义网络

```bash
docker network create app-net
docker run -d --name db --network app-net postgres:16-alpine
docker run -d --name api --network app-net -p 8080:8080 myapi:v1

# api 容器内可以直接访问 db:5432
docker exec -it api sh -c "getent hosts db"
```

同一自定义网络中的容器可以通过容器名互相解析，比使用 IP 更稳定。

## 生产最佳实践

**镜像方面**

- 使用精简基础镜像（如 `alpine`、`slim`），固定版本标签
- 多阶段构建，只保留运行所需产物
- 使用 `.dockerignore` 排除无关文件与本地配置
- 镜像内不要包含密钥、`.env`、数据库文件
- 以非 root 用户运行

**运行方面**

- 配置健康检查（HEALTHCHECK）与重启策略
- 设置日志驱动与日志轮转，避免日志撑满磁盘
- 限制资源：`--memory`、`--cpus`、`--pids-limit`
- 敏感配置通过环境变量或 Secret 注入
- 重要数据使用卷并定期备份

```bash
docker run -d --name api \
  --memory=512m --cpus=1 \
  --pids-limit=256 \
  --restart unless-stopped \
  --health-cmd "wget -qO- http://127.0.0.1:8080/health" \
  --health-interval 30s \
  myapi:v1
```

## 排错速查

```bash
docker ps -a                       # 看容器是否反复重启
docker logs --tail 200 <容器名>     # 看应用日志
docker inspect <容器名>             # 看挂载、环境变量、健康状态
docker exec -it <容器名> sh         # 进入容器内部检查
docker stats                       # 看 CPU 与内存占用
```

> 恭喜你完成 Docker 入门课程！尝试把 BaldSquad 或自己的项目用 Docker Compose 跑起来吧。
