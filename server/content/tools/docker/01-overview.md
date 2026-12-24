---
title: 课程介绍与学习目标
summary: 理解容器与虚拟机、镜像与容器的关系，完成 Docker 安装与第一个容器运行。
quiz:
  - question: "Docker 中“镜像”和“容器”的关系是？"
    options:
      - "镜像是只读模板，容器是镜像的运行实例"
      - "容器是模板，镜像运行后生成容器"
      - "二者完全相同"
    answer: 0
    explanation: "镜像包含应用运行所需的代码、运行时与配置；容器是基于镜像启动的一个隔离运行实例。"
  - question: "下列哪项是容器相比虚拟机的特点？"
    options:
      - "共享宿主机内核，启动更快、占用资源更少"
      - "每个容器都需要完整的操作系统内核"
      - "不能进行网络通信"
    answer: 0
    explanation: "容器共享宿主机内核，通过命名空间与 cgroups 实现隔离，因此比虚拟机更轻量。"
---

Docker 把应用及其依赖打包成标准化的镜像，使软件在任何支持 Docker 的环境中都能以一致的方式运行，解决“在我电脑上能跑”的经典问题。

## 课程简介

本课程从基础概念讲起，覆盖镜像与容器操作、Dockerfile 编写、Docker Compose 编排、数据卷与网络，以及生产环境的最佳实践。

## 学习目标

完成本课程后，你将能够：

- 说出容器、镜像、仓库的关系及适用场景
- 熟练使用 run、ps、logs、exec、stop、rm 等常用命令
- 编写合理的 Dockerfile 并构建体积更小的镜像
- 使用 Docker Compose 编排多服务应用
- 使用数据卷与自定义网络，并遵循镜像构建与运行的最佳实践

## 类比理解

| Docker 概念 | 类比 |
| --- | --- |
| 镜像（Image） | 软件安装包 / 类模板 |
| 容器（Container） | 运行中的软件 / 对象实例 |
| 仓库（Registry） | 应用商店，如 Docker Hub |
| Dockerfile | 制作安装包的说明文件 |
| 数据卷（Volume） | 可插拔的外置硬盘，独立于容器生命周期 |

## 安装与验证

```bash
docker --version
docker info
```

## 运行第一个容器

```bash
docker run --rm hello-world
docker run -d --name web -p 8080:80 nginx:1.27-alpine
docker ps
curl http://127.0.0.1:8080/
```

- `-d` 后台运行
- `--name` 给容器命名
- `-p 8080:80` 把宿主机 8080 端口映射到容器 80 端口
- `--rm` 容器退出后自动删除

> 小提示：学习阶段可以放心使用 `--rm` 和 `docker system prune` 清理不再使用的容器与镜像。
