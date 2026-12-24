---
title: 课程介绍与学习目标
summary: 理解版本控制与 Git 的基本概念，完成安装与全局配置。
quiz:
  - question: "Git 属于哪一类版本控制系统？"
    options:
      - "分布式版本控制系统"
      - "集中式版本控制系统"
      - "文件同步工具"
    answer: 0
    explanation: "Git 是分布式版本控制系统，每个开发者本地都有完整的仓库历史，可以离线提交。"
  - question: "首次使用 Git 时，配置提交者信息应使用哪条命令？"
    options:
      - "git config --global user.name \"你的名字\""
      - "git init user"
      - "git login --name"
    answer: 0
    explanation: "提交前需要配置 `user.name` 与 `user.email`，`--global` 表示对当前用户所有仓库生效。"
---

Git 是目前最流行的版本控制系统，用来记录代码的每一次修改、回退到历史版本，并支持多人协作开发。

## 课程简介

本课程面向 Git 零基础学习者，从安装配置开始，讲解提交、分支、合并、远程协作与回退技巧，帮助你从容应对日常开发中的版本管理问题。

## 学习目标

完成本课程后，你将能够：

- 理解工作区、暂存区、版本库三个区域的作用
- 完成日常的 `status / add / commit / log / diff` 操作
- 创建、切换、合并分支并解决冲突
- 使用远程仓库进行 clone、pull、push 与 Pull Request 协作
- 掌握 reset、revert、restore、stash、reflog 等回退与排错方法

## 安装与配置

```bash
git --version

git config --global user.name "Your Name"
git config --global user.email "you@example.com"

# 查看配置
git config --list
```

## 初始化仓库

```bash
mkdir my-project && cd my-project
git init
git status
```

`git init` 会在当前目录创建隐藏的 `.git` 目录，所有版本历史都保存在其中。

## Git 与集中式版本控制系统的区别

| 特性 | Git（分布式） | 集中式（如 SVN） |
| --- | --- | --- |
| 完整历史 | 每个本地仓库都有 | 只在中央服务器 |
| 离线提交 | 支持 | 不支持 |
| 分支成本 | 非常低 | 相对较高 |
| 协作方式 | 克隆 + 拉取 / 推送 | 直接连接服务器 |

> 小提示：Git 的每个提交都是一份完整快照，并有唯一哈希标识，理解这一点有助于掌握后续的分支与回退。
