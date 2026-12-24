---
title: Dockerfile 与镜像构建
summary: 掌握 Dockerfile 常用指令、层缓存原理、.dockerignore 以及多阶段构建与非 root 运行。
quiz:
  - question: "在 Dockerfile 中，用于定义容器启动时默认执行命令的指令是？"
    options:
      - "CMD"
      - "COPY"
      - "ENV"
    answer: 0
    explanation: "`CMD` 定义容器启动时执行命令，可被 `docker run` 后面的命令覆盖；`ENTRYPOINT` 定义入口程序。"
  - question: "为什么在 Dockerfile 中先 COPY package.json 并安装依赖，再 COPY 其他源码？"
    options:
      - "利用层缓存，源码变化时不必重新安装依赖"
      - "Docker 语法强制要求"
      - "可以减少网络请求数量"
    answer: 0
    explanation: "Docker 按层缓存构建结果，依赖文件未变化时安装依赖步骤会命中缓存，显著加快构建。"
---

## 常用指令

```dockerfile
FROM node:22-alpine

WORKDIR /app

ENV NODE_ENV=production

COPY package.json pnpm-lock.yaml ./
RUN corepack enable && pnpm install --frozen-lockfile

COPY . .

EXPOSE 3000

CMD ["node", ".output/server/index.mjs"]
```

| 指令 | 作用 |
| --- | --- |
| `FROM` | 指定基础镜像 |
| `WORKDIR` | 设置后续命令的工作目录 |
| `COPY` / `ADD` | 复制文件（优先使用 COPY） |
| `RUN` | 构建镜像时执行命令，如安装依赖 |
| `ENV` | 设置环境变量 |
| `EXPOSE` | 声明容器监听端口（仅说明作用） |
| `CMD` | 容器启动时的默认命令 |
| `ENTRYPOINT` | 入口程序，参数可被 CMD 或命令行补充 |
| `USER` | 指定运行用户，生产镜像建议使用非 root |

## 构建与运行

```bash
docker build -t myapp:v1 .
docker run --rm -p 3000:3000 myapp:v1
docker run --rm myapp:v1 echo "override"
```

## 层缓存

- 每条指令都会生成一层，**顺序很重要**：变化频繁的指令放后面
- 先复制依赖清单并安装，再复制业务代码，可最大化利用缓存
- 使用 `.dockerignore` 排除 `node_modules`、`.git`、构建产物等无关文件

```text
node_modules
.git
.env
dist
```

## 多阶段构建

```dockerfile
FROM node:22-alpine AS build
WORKDIR /app
RUN corepack enable && corepack prepare pnpm@10 --activate
COPY package.json pnpm-lock.yaml ./
RUN pnpm install --frozen-lockfile
COPY . .
RUN pnpm build

FROM node:22-alpine
WORKDIR /app
ENV NODE_ENV=production
COPY --from=build --chown=node:node /app/.output ./.output
USER node
EXPOSE 3000
CMD ["node", ".output/server/index.mjs"]
```

最终镜像只包含运行产物，不包含源码、开发依赖与构建工具，体积更小、攻击面更小。

## 非 root 运行

```dockerfile
RUN addgroup -S app && adduser -S -G app -h /app app
WORKDIR /app
COPY --chown=app:app . .
USER app
```

> 小提示：给镜像打上明确版本号和来源标签，避免使用过大的基础镜像（如完整版 ubuntu）。
