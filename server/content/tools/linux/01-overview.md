---
title: 课程介绍与学习目标
summary: 认识终端、Shell 与路径概念，掌握远程登录与查看帮助的基本方法。
quiz:
  - question: "在 Linux 中，`/home` 目录通常用于存放什么内容？"
    options:
      - "普通用户的家目录"
      - "系统配置文件"
      - "临时文件"
    answer: 0
    explanation: "`/home` 下是各个普通用户的家目录，例如用户 alice 的家目录是 `/home/alice`。"
  - question: "查看某个命令的使用帮助，最常用的方式是？"
    options:
      - "man 命令名 或 命令名 --help"
      - "list 命令名"
      - "run 命令名"
    answer: 0
    explanation: "`man` 提供完整手册，`--help` 输出简明用法，两者都是查看帮助的常用方式。"
---

Linux 是服务器领域最主流的操作系统，掌握常用命令是与服务器打交道的基础。

## 课程简介

本课程覆盖 Linux 日常操作最常用的几类命令：文件与目录、文本查看与处理、权限与进程、网络与软件包管理。每章都配有小练习与常见坑点提示。

## 学习目标

完成本课程后，你将能够：

- 理解路径、Shell 与常见目录的用途，使用 SSH 登录远程服务器
- 熟练进行文件与目录的创建、复制、移动、删除和查找
- 用 grep、wc、sort、uniq 等工具处理文本与日志
- 管理文件权限、用户与进程
- 使用网络命令排查端口与连通性问题，并了解常用软件包管理方式

## 终端与 Shell

- **Shell**：命令解释器，最常见的是 bash
- **终端（Terminal）**：与 Shell 交互的窗口
- **提示符**：表示当前用户、主机名与所在路径

```bash
whoami          # 当前用户
hostname        # 主机名
pwd             # 当前目录
echo $SHELL     # 当前 Shell
```

## 路径概念

```bash
# 绝对路径：从根目录 / 开始
cd /etc/nginx

# 相对路径：相对于当前目录
cd ./conf
cd ../logs

# 特殊路径
cd ~            # 家目录
cd -            # 上一次所在目录
```

## 远程登录

```bash
ssh user@192.168.1.10
ssh -p 2222 user@example.com
scp app.tar.gz user@example.com:/opt/app/
```

> 小提示：按上下方向键可以翻看历史命令；按 Tab 键可以自动补全命令与路径，能大幅减少输入错误。
