---
title: 提交与工作区
summary: 理解工作区、暂存区与版本库，掌握日常提交、查看差异与忽略文件的配置。
quiz:
  - question: "`git add` 命令把修改放到了哪个区域？"
    options:
      - "暂存区（staging area）"
      - "远程仓库"
      - "回收站"
    answer: 0
    explanation: "`git add` 将工作区的改动添加到暂存区，准备纳入下一次提交。"
  - question: "查看工作区与暂存区之间差异的命令是？"
    options:
      - "git diff"
      - "git log"
      - "git status"
    answer: 0
    explanation: "`git diff` 查看尚未暂存的改动；`git diff --staged` 查看已暂存的改动。"
---

## 三个区域

```
工作区（Working Directory） → 暂存区（Index / Stage） → 版本库（Repository）
         git add                    git commit
```

1. 在工作区编辑文件
2. 用 `git add` 把想提交的改动放入暂存区
3. 用 `git commit` 生成一次提交，保存到版本库

## 日常操作流

```bash
git status                 # 查看当前状态
git diff                   # 查看未暂存的修改
git add README.md          # 暂存单个文件
git add .                  # 暂存所有修改（注意被 .gitignore 忽略的文件不会加入）
git commit -m "docs: 更新 README 使用说明"

git log --oneline -5       # 查看最近 5 条提交
git show HEAD              # 查看最新提交的详细内容
```

## 提交信息规范

推荐使用“类型: 说明”的格式，让历史清晰可读：

```bash
git commit -m "feat: 新增课程分类筛选"
git commit -m "fix: 修复登录失败后未提示的问题"
git commit -m "docs: 补充部署文档"
git commit -m "refactor: 抽离课程服务层"
```

常见类型：`feat` 新功能、`fix` 修复、`docs` 文档、`refactor` 重构、`test` 测试、`chore` 构建与工具。

## 忽略文件 .gitignore

不希望提交的文件（依赖目录、构建产物、本地配置）写进 `.gitignore`：

```bash
node_modules/
dist/
.env
*.log
```

注意：`.gitignore` 只对未跟踪文件生效，已经提交过的文件需要先 `git rm --cached <file>`。

> 小提示：提交前习惯性执行 `git status` 与 `git diff`，确认没有把密钥或无关改动提交进去。
