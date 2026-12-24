---
title: 镜像与容器常用命令
summary: 掌握镜像拉取与查看、容器生命周期管理、日志查看与进入容器等日常命令。
quiz:
  - question: "希望进入正在运行的容器内部执行命令，应使用哪个命令？"
    options:
      - "docker exec -it 容器名 sh"
      - "docker run -it 容器名"
      - "docker attach logs"
    answer: 0
    explanation: "`docker exec -it` 在运行中的容器内启动新进程并分配交互终端；`docker run` 会创建新容器。"
  - question: "查看容器实时输出日志的命令是？"
    options:
      - "docker logs -f 容器名"
      - "docker log 容器名"
      - "docker cat 容器名"
    answer: 0
    explanation: "`docker logs -f` 持续输出容器日志，排查启动失败与运行错误时非常常用。"
---

## 镜像操作

```bash
docker pull nginx:1.27-alpine     # 拉取镜像
docker images                     # 查看本地镜像
docker image inspect nginx:1.27-alpine | head -n 20
docker tag myapp:latest registry.example.com/team/myapp:v1
docker push registry.example.com/team/myapp:v1
docker rmi nginx:1.27-alpine      # 删除镜像
```

> 注意：不要使用 `nginx:latest` 作为生产标签，固定版本号（如 `1.27-alpine`）能保证构建可复现。

## 运行容器

```bash
docker run -d \
  --name baldsquad-server \
  -p 18080:18080 \
  -e APP_ENV=production \
  -v /opt/baldsquad/data:/app/data \
  myapp:v1

docker run --rm -it alpine:3.20 sh
```

常用参数：

| 参数 | 作用 |
| --- | --- |
| `-d` | 后台运行 |
| `-p 宿主机端口:容器端口` | 端口映射 |
| `-e KEY=VALUE` | 环境变量 |
| `-v 宿主机路径:容器路径` | 挂载数据卷 |
| `--name` | 指定容器名 |
| `--restart unless-stopped` | 异常退出自动重启 |

## 容器生命周期

```bash
docker ps                  # 运行中的容器
docker ps -a               # 所有容器（含已停止）
docker stop baldsquad-server
docker start baldsquad-server
docker restart baldsquad-server
docker rm baldsquad-server            # 删除已停止的容器
docker rm -f baldsquad-server         # 强制删除运行中的容器
```

## 日志与排错

```bash
docker logs baldsquad-server
docker logs -f --tail 100 baldsquad-server

docker exec -it baldsquad-server sh
docker exec baldsquad-server ls /app

docker inspect baldsquad-server | grep -i status
docker stats                          # 实时资源占用
```

## 资源清理

```bash
docker container prune        # 清理已停止容器
docker image prune            # 清理悬空镜像
docker system df              # 查看占用情况
docker system prune -a        # 大扫除（谨慎）
```

> 小提示：容器本身应该是“无状态”的，日志与数据应输出到标准输出或挂载卷，而不要把重要数据放在容器可写层里。
