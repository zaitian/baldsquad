---
title: 文件与目录操作
summary: 掌握 pwd、ls、cd、mkdir、cp、mv、rm、touch、find 等常用文件操作命令。
quiz:
  - question: "递归创建多级目录并打印创建过程，应该使用哪条命令？"
    options:
      - "mkdir -p a/b/c"
      - "mkdir a/b/c"
      - "touch -r a/b/c"
    answer: 0
    explanation: "`mkdir -p` 会按需创建父目录，父目录已存在也不会报错。"
  - question: "在当前目录及子目录中按文件名查找 `*.log` 文件，正确写法是？"
    options:
      - "find . -name \"*.log\""
      - "ls *.log"
      - "grep \"*.log\""
    answer: 0
    explanation: "`find` 指定路径并配合 `-name` 可以递归查找文件；`ls` 只列出当前目录内容。"
---

## 查看与切换目录

```bash
pwd                 # 显示当前路径
ls                  # 列出当前目录
ls -la              # 显示隐藏文件与详细信息
ls -lh              # 以易读单位显示文件大小
cd /var/log         # 切换目录
cd ..               # 返回上一级
```

## 创建与删除

```bash
mkdir demo                  # 创建目录
mkdir -p demo/a/b/c         # 递归创建多级目录
touch note.txt              # 创建空文件或更新时间戳
rm note.txt                 # 删除文件
rm -r demo                  # 递归删除目录（危险，确认路径！）
rm -rf demo                 # 强制递归删除（更危险）
```

> 警告：Linux 没有回收站，`rm -rf` 删除后无法恢复，执行前务必确认路径。

## 复制与移动

```bash
cp app.conf app.conf.bak        # 复制文件
cp -r static /var/www/          # 递归复制目录
mv old.txt new.txt              # 重命名
mv app.conf /etc/app/           # 移动文件
```

## 查看文件信息

```bash
file app.tar.gz      # 查看文件类型
stat app.conf        # 查看详细元信息
du -sh /var/www      # 统计目录占用空间
```

## 查找文件

```bash
# 按名称查找
find /var/log -name "*.log"

# 按类型查找目录
find . -type d -name "node_modules"

# 查找 7 天以前修改的文件
find /tmp -type f -mtime +7

# 查找后批量操作（示例：先确认再删除）
find /tmp -type f -name "*.tmp" -print
find /tmp -type f -name "*.tmp" -delete
```

## 通配符

```bash
ls *.md          # 所有 .md 文件
ls app-?.log     # 匹配单个字符
ls {a,b}.txt     # 匹配 a.txt 和 b.txt（bash 花括号展开）
```

> 小提示：路径中包含空格时使用引号包裹：`cd "my folder"`。
