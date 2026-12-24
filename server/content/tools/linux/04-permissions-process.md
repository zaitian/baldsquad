---
title: 权限、用户与进程管理
summary: 理解文件权限 rwx 与数字表示，掌握 chmod、chown、用户切换及进程查看与结束方法。
quiz:
  - question: "将文件权限设置为“所有者可读写执行，同组用户可读执行，其他人只读”，对应数字是？"
    options:
      - "\"754\""
      - "\"644\""
      - "\"777\""
    answer: 0
    explanation: "rwx=7、r-x=5、r--=4，因此权限为 754；644 是普通文件常用权限，777 过于危险。"
  - question: "根据 PID 强制结束进程使用哪条命令？"
    options:
      - "kill -9 <PID>"
      - "stop <PID>"
      - "ps -9 <PID>"
    answer: 0
    explanation: "`kill -9` 发送 SIGKILL 强制终止；先尝试 `kill <PID>`（SIGTERM）让进程优雅退出更推荐。"
---

## 文件权限

`ls -l` 输出的第一列表示权限，例如 `-rwxr-xr--`：

- 第 1 位：文件类型（`-` 普通文件，`d` 目录）
- 接下来 3 位：所有者权限 `rwx`
- 接着 3 位：所属组权限 `r-x`
- 最后 3 位：其他用户权限 `r--`

| 权限 | 字母 | 数字 |
| --- | --- | --- |
| 读 | r | 4 |
| 写 | w | 2 |
| 执行 | x | 1 |

```bash
chmod +x deploy.sh              # 增加执行权限
chmod 644 app.conf              # rw-r--r--
chmod 755 deploy.sh             # rwxr-xr-x
chmod -R 750 /opt/app/data      # 递归修改目录权限
```

## 所有者与用户组

```bash
chown www-data:www-data app.conf
chown -R app:app /opt/app
id                              # 查看当前用户与所属组
groups                          # 查看所属组
```

普通用户切换管理员身份通常使用 `sudo`：

```bash
sudo systemctl restart nginx
sudo -i                         # 切换到 root
su - app                        # 切换到 app 用户
```

## 进程查看

```bash
ps aux                          # 查看所有进程
ps aux | grep nginx             # 查看指定进程
top                             # 实时查看资源占用（htop 更友好）
```

## 结束进程

```bash
kill 12345                      # 发送 SIGTERM，优雅退出
kill -9 12345                   # 强制终止（SIGKILL）
pkill -f "node server.js"       # 按命令行关键字结束进程
```

## 后台运行

```bash
python app.py &                 # 后台运行
nohup python app.py > app.log 2>&1 &    # 退出终端后继续运行
jobs                            # 查看当前会话后台任务
fg %1                           # 调回前台
```

生产环境更推荐使用 `systemd` 或 `supervisor` 管理常驻进程：

```bash
sudo systemctl start myapp
sudo systemctl status myapp
sudo systemctl enable myapp
```

> 小提示：服务无法启动时先看日志：`journalctl -u myapp -n 100 --no-pager`。
