---
title: 网络、软件包与常用排错
summary: 掌握网络连通性检查、端口与资源查看，以及 apt/yum 等包管理器的基本用法。
quiz:
  - question: "查看本机监听的 TCP 端口和对应进程，推荐使用哪条命令？"
    options:
      - "ss -tlnp"
      - "ls -port"
      - "ping -p"
    answer: 0
    explanation: "`ss -tlnp` 列出监听中的 TCP 端口及进程；老系统常用 `netstat -tlnp`。"
  - question: "在 Ubuntu / Debian 系统上安装软件包使用的命令是？"
    options:
      - "apt install nginx"
      - "yum install nginx"
      - "brew install nginx"
    answer: 0
    explanation: "Debian 系使用 apt，RedHat 系使用 yum/dnf；macOS 使用 brew。"
---

## 网络连通性检查

```bash
ping -c 4 example.com        # 测试连通性
curl -I https://example.com  # 查看网页响应头
curl -v http://127.0.0.1:8080/api/health   # 调试接口
wget https://example.com/file.tar.gz       # 下载文件
```

## 网络接口与 DNS

```bash
ip addr                      # 查看网卡与 IP 地址
ip route                     # 查看路由表
cat /etc/resolv.conf         # 查看 DNS 配置
nslookup example.com         # 域名解析查询
```

## 端口与连接

```bash
ss -tlnp                     # 查看监听中的 TCP 端口
ss -tulnp                    # 包含 UDP
```

还可以直接检查某个端口是否连通：

```bash
curl -sS -o /dev/null -w "%{http_code}\n" http://127.0.0.1:8080/api/health
```

## 磁盘与内存

```bash
df -h                        # 各挂载点磁盘使用情况
du -sh /var/log/*            # 统计目录占用
free -h                      # 内存使用情况
```

排查“磁盘满了”时，可以从根目录逐层查看大文件：

```bash
sudo du -xh --max-depth=1 / | sort -h | tail -n 10
```

## 软件包管理

```bash
# Debian / Ubuntu
sudo apt update
sudo apt install nginx
sudo apt remove nginx

# CentOS / Rocky / Fedora
sudo yum install nginx
sudo dnf install nginx
```

## 常用排错顺序

1. 服务是否运行：`systemctl status myapp`
2. 端口是否监听：`ss -tlnp | grep 8080`
3. 本机能否访问：`curl http://127.0.0.1:8080/`
4. 防火墙是否放行：`sudo ufw status` 或 `firewall-cmd --list-all`
5. 看日志定位错误：`journalctl -u myapp -n 200 --no-pager`

> 恭喜你完成 Linux 命令基础课程！建议在本地虚拟机或 WSL 中动手练习以上命令，熟能生巧。
