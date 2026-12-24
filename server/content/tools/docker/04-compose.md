---
title: Docker Compose 编排
summary: 使用 docker-compose.yml 定义多服务应用，掌握服务依赖、网络、卷、环境变量与常用命令。
quiz:
  - question: "Docker Compose 中控制服务启动顺序和依赖关系的字段是？"
    options:
      - "depends_on"
      - "link_on"
      - "require"
    answer: 0
    explanation: "`depends_on` 声明服务依赖；配合 `condition: service_healthy` 可以等待依赖服务健康后再启动。"
  - question: "启动 Compose 中定义的全部服务并后台运行的命令是？"
    options:
      - "docker compose up -d"
      - "docker compose run all"
      - "docker compose start --all"
    answer: 0
    explanation: "`docker compose up -d` 会构建或拉取镜像并在后台启动服务。"
---

当应用由多个服务组成（如前端 + 后端 + 数据库）时，使用 Docker Compose 可以用一个配置文件统一管理。

## docker-compose.yml 示例

```yaml
services:
  server:
    build: ./server
    restart: unless-stopped
    environment:
      APP_ENV: production
      DB_PATH: /app/data/app.db
      JWT_SECRET: ${JWT_SECRET}
    volumes:
      - ./server/data:/app/data
    ports:
      - "127.0.0.1:18080:18080"
    healthcheck:
      test: ["CMD", "wget", "-q", "-O", "/dev/null", "http://127.0.0.1:18080/api/health"]
      interval: 30s
      timeout: 5s
      retries: 3

  web:
    build: ./web
    restart: unless-stopped
    environment:
      NODE_ENV: production
      API_PROXY_TARGET: http://server:18080
    depends_on:
      server:
        condition: service_healthy
    ports:
      - "127.0.0.1:3000:3000"
```

要点：

- 同一个 Compose 文件中的服务默认加入同一网络，可通过**服务名**互相访问（如 `http://server:18080`）
- `${VAR}` 会从 `.env` 或环境变量读取，适合放密钥配置
- `restart: unless-stopped` 让服务异常退出后自动重启
- `healthcheck` 配合 `depends_on.condition` 保证启动顺序可靠

## 常用命令

```bash
docker compose up -d --build      # 构建镜像并后台启动
docker compose ps                 # 查看服务状态
docker compose logs -f server     # 查看指定服务日志
docker compose stop               # 停止服务
docker compose down               # 停止并删除容器/网络
docker compose config             # 校验配置文件
docker compose exec server sh     # 进入运行中的服务
```

## 环境变量与扩展

```bash
# .env 文件（不要提交到仓库）
JWT_SECRET=please-change-me
```

```yaml
services:
  worker:
    image: myworker:v1
    profiles: ["worker"]    # 仅在 docker compose --profile worker up 时启动
```

`profiles` 适合把可选服务（如 Nginx、定时任务）从默认启动中分离。

## 实验建议

1. 先用 `docker compose up -d` 启动一个单服务应用
2. 逐步添加第二个服务，通过服务名互相访问
3. 为服务补充 healthcheck、卷挂载与环境变量，观察 `docker compose ps` 的状态变化

> 小提示：`docker compose config` 可以检查最终解析后的配置，排查变量未生效等问题非常方便。
