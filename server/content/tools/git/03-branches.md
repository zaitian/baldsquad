---
title: 分支与合并
summary: 理解 Git 分支的本质，掌握创建、切换、合并分支以及解决冲突的完整流程。
quiz:
  - question: "创建并切换到新分支 `feature/login` 的命令是？"
    options:
      - "git switch -c feature/login"
      - "git branch feature/login 直接切换"
      - "git merge feature/login"
    answer: 0
    explanation: "`git switch -c`（或旧写法 `git checkout -b`）会创建分支并立即切换过去。"
  - question: "合并分支出现冲突时，正确的处理步骤是？"
    options:
      - "手动编辑冲突文件，add 后 commit 完成合并"
      - "直接删除冲突文件"
      - "反复执行 git merge"
    answer: 0
    explanation: "冲突文件会包含冲突标记，编辑保留正确内容后 `git add`，再 `git commit` 完成合并。"
---

## 分支的本质

Git 分支本质上只是指向某次提交的可移动指针。创建分支非常轻量，因此推荐“每个需求一个新分支”。

## 常用分支命令

```bash
git branch                      # 查看本地分支
git branch -a                   # 查看所有分支（含远程）
git switch -c feature/login     # 创建并切换到新分支
git switch main                 # 切换分支
git branch -d feature/login     # 删除已合并的分支
```

## 合并分支

```bash
# 假设要把 feature/login 合并进 main
git switch main
git pull
git merge feature/login
```

合并有两种常见方式：

| 方式 | 命令 | 特点 |
| --- | --- | --- |
| 快进合并 | `git merge feature` | 历史保持一条直线 |
| 三方合并 | `git merge --no-ff feature` | 保留分支记录，方便回溯 |
| 变基 | `git rebase main` | 提交历史更整洁，但会改写提交哈希 |

## 解决冲突

当两个分支修改了同一文件的同一区域，合并时会产生冲突：

```bash
git merge feature/login
# Auto-merging src/app.vue
# CONFLICT (content): Merge conflict in src/app.vue
```

冲突文件内会出现标记：

```text
<<<<<<< HEAD
<button>登录</button>
=======
<button>立即登录</button>
>>>>>>> feature/login
```

处理步骤：

1. 打开冲突文件，保留正确内容并删除 `<<<<<<<`、`=======`、`>>>>>>>` 标记
2. `git add <冲突文件>` 标记为已解决
3. `git commit` 完成合并；中途想放弃合并执行 `git merge --abort`

```bash
git status          # 查看哪些文件冲突
git add src/app.vue
git commit -m "merge: 合并登录功能分支"
```

> 小提示：在多人协作中，尽量避免多个分支长时间修改同一文件的同一区域，可以减少冲突。
