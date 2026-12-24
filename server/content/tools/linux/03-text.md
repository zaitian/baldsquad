---
title: 文本查看与处理
summary: 熟练使用 cat、less、head、tail、grep、wc、sort、uniq、cut 等工具查看和处理日志与文本。
quiz:
  - question: "实时追踪日志文件新增内容，应使用哪条命令？"
    options:
      - "tail -f app.log"
      - "head app.log"
      - "cat app.log"
    answer: 0
    explanation: "`tail -f` 会持续输出文件末尾新增的内容，常用于观察运行日志。"
  - question: "统计文件中包含 \"ERROR\" 的行数，正确组合是？"
    options:
      - "grep \"ERROR\" app.log | wc -l"
      - "grep -c \"ERROR\" 不能使用"
      - "wc \"ERROR\" app.log"
    answer: 0
    explanation: "`grep` 过滤出匹配行，再通过管道传给 `wc -l` 统计行数；`grep -c` 也可以直接统计匹配行数。"
---

## 查看文件内容

```bash
cat app.conf               # 输出整个文件（适合小文件）
less /var/log/syslog       # 分页查看，/ 搜索，q 退出
head -n 20 app.log         # 查看前 20 行
tail -n 50 app.log         # 查看最后 50 行
tail -f app.log            # 实时追踪新增日志
```

## grep：文本搜索

```bash
grep "error" app.log              # 搜索包含 error 的行
grep -i "error" app.log           # 忽略大小写
grep -n "error" app.log           # 显示行号
grep -c "error" app.log           # 统计匹配行数
grep -r "TODO" ./src              # 递归搜索目录
grep -v "DEBUG" app.log           # 反向匹配：排除包含 DEBUG 的行
grep -E "error|warn" app.log      # 使用扩展正则
```

## 统计与排序

```bash
wc -l app.log                     # 行数
wc -w app.log                     # 单词数
du -sh node_modules               # 目录大小

sort names.txt                    # 按字典排序
sort -n numbers.txt               # 按数值排序
sort -r names.txt                 # 倒序
```

## 组合管道处理日志

```bash
# 统计访问日志中出现次数最多的前 5 个 IP
awk '{print $1}' access.log | sort | uniq -c | sort -rn | head -n 5

# 统计每种状态码数量
awk '{print $9}' access.log | sort | uniq -c

# 找出日志中包含 ERROR 的前 10 行
grep "ERROR" app.log | head -n 10
```

## cut 与 sed 简介

```bash
cut -d',' -f1,3 users.csv         # 按逗号分隔取第 1、3 列
cut -c1-10 app.log                # 取每行前 10 个字符

sed 's/http/https/g' urls.txt     # 替换文本
sed -n '10,20p' app.log           # 只打印第 10 到 20 行
sed -i 's/old/new/g' config.txt   # 直接修改文件（谨慎）
```

## 压缩与解压

```bash
tar -czf backup.tar.gz /var/www/app     # 打包并 gzip 压缩
tar -xzf backup.tar.gz                  # 解压
tar -tzf backup.tar.gz                  # 查看归档内容
unzip package.zip -d target             # 解压 zip
```

> 小提示：管道 `|` 是 Linux 强大的核心，把简单命令组合起来就能完成复杂的数据处理。
