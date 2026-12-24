---
title: 回退与常见排错
summary: 掌握 reset、revert、restore、stash 与 reflog 的用法，在出错时从容恢复到正确状态。
quiz:
  - question: "已经推送到远程的公共提交需要撤销，推荐使用哪个命令？"
    options:
      - "git revert"
      - "git reset --hard"
      - "git clean -fd"
    answer: 0
    explanation: "`git revert` 会生成一个新的反向提交，不修改历史，适合已共享的提交；`reset --hard` 会改写历史，只适合本地未推送提交。"
  - question: "`git stash` 的作用是什么？"
    options:
      - "临时保存当前未提交的修改"
      - "删除本地仓库"
      - "切换远程分支"
    answer: 0
    explanation: "`git stash` 把当前工作区与暂存区的改动暂存起来，方便切换分支或拉取代码，之后可 `git stash pop` 恢复。"
---

## 撤销本地修改

```bash
# 撤销工作区某个文件的修改（恢复到暂存区/版本库内容）
git restore README.md
# 旧写法：git checkout -- README.md

# 撤销暂存区（取消 git add）
git restore --staged README.md
# 旧写法：git reset HEAD README.md
```

## reset 的三种模式

```bash
git reset --soft HEAD~1    # 撤销提交，改动保留在暂存区
git reset --mixed HEAD~1   # 撤销提交与暂存，改动保留在工作区（默认）
git reset --hard HEAD~1    # 撤销提交并丢弃所有改动（危险）
```

| 模式 | 提交记录 | 暂存区 | 工作区 |
| --- | --- | --- | --- |
| `--soft` | 回退 | 保留 | 保留 |
| `--mixed` | 回退 | 重置 | 保留 |
| `--hard` | 回退 | 重置 | 丢弃 |

## revert：安全撤销已推送提交

```bash
git revert abc1234
git revert HEAD~2..HEAD      # 连续撤销多个提交
```

`revert` 生成新提交来抵消指定提交，不会改写历史，适合多人共享的分支。

## stash：临时保存工作区

```bash
git stash push -m "登录页草稿"
git stash list
git stash pop                  # 恢复最近一次并删除记录
git stash apply stash@{1}      # 恢复指定记录但保留记录
git stash drop                 # 删除最近一次记录
```

## reflog：找回“丢失”的提交

误执行 `git reset --hard` 后，可以通过引用日志找回：

```bash
git reflog
# 找到目标提交哈希后
git reset --hard <目标提交哈希>
```

`git reflog` 记录了本地 HEAD 的移动历史，默认保留 90 天，是本地误操作的“后悔药”。

## 其他常用排错

```bash
# 丢弃所有未跟踪文件（谨慎：会删除新建文件）
git clean -fd -n     # 先预览
git clean -fd

# 查看某次提交修改了哪些文件
git show --stat abc1234

# 查看某个文件的修改历史
git log -p -- README.md

# 查找是哪次提交引入了某行代码
git log -S "someString" --oneline
```

> 恭喜你完成 Git 入门课程！建议把日常项目纳入 Git 管理，并坚持小步提交、清晰提交信息的好习惯。
