---
title: 远程协作与 Pull Request
summary: 掌握远程仓库的克隆、拉取、推送、标签管理，以及基于 Pull Request 的团队协作流程。
quiz:
  - question: "`git pull` 等价于哪两条命令的组合？"
    options:
      - "git fetch + git merge"
      - "git clone + git push"
      - "git add + git commit"
    answer: 0
    explanation: "`git pull` 会先拉取远程更新（fetch），再合并到当前分支（merge，或配置为 rebase）。"
  - question: "把本地 `main` 分支推送到远程 `origin` 并设置跟踪关系的命令是？"
    options:
      - "git push -u origin main"
      - "git push main origin"
      - "git remote add main"
    answer: 0
    explanation: "`git push -u origin main` 推送分支并把 origin/main 设为上游分支，之后可直接 `git push`。"
---

## 关联远程仓库

```bash
git remote add origin git@github.com:username/repo.git
git remote -v
```

## 克隆与同步

```bash
git clone git@github.com:username/repo.git
git fetch origin
git pull --ff-only
git push -u origin main
```

- `fetch`：只下载远程更新，不合并
- `pull`：下载并合并远程分支
- `push`：把本地提交上传到远程仓库

## 团队协作流程

1. 从 `main` 创建功能分支：`git switch -c feature/xxx`
2. 开发并小步提交：`git add . && git commit -m "feat: ..."`
3. 推送分支：`git push -u origin feature/xxx`
4. 在 GitHub / GitLab 创建 Pull Request（Merge Request），请求代码评审
5. 评审通过并合并进 `main`，同步删除功能分支
6. 本地切回 `main` 并 `git pull` 同步最新代码

## Fork 协作（开源项目常见）

```bash
# 1. 在 GitHub 上 Fork 原仓库到自己的账号
git clone git@github.com:your-name/project.git
git remote add upstream git@github.com:original/project.git

# 2. 保持与上游同步
git fetch upstream
git switch main
git merge upstream/main
git push origin main
```

## 标签 Tag

发布版本时打标签，便于回溯：

```bash
git tag -a v1.0.0 -m "首个正式版本"
git push origin v1.0.0
git tag            # 查看所有标签
```

## 常见问题

- 推送被拒绝：先 `git pull --rebase` 同步远程提交，再推送
- 远程地址填错：`git remote set-url origin <新地址>`
- 更换默认分支：在平台设置中修改后执行 `git fetch --prune`

> 小提示：提交前先 `git pull` 同步，能显著减少推送冲突。
