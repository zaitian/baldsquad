# BaldSquad 部署与运维手册

> 适用版本：M1 可上线基线（Go + Gin + SQLite 后端 / Nuxt 3 SSR 前端）
> 目标：在新机器上按本文档 30 分钟内完成部署，并具备升级、回滚、备份与恢复能力。

## 1. 部署架构

```
用户浏览器
   │  HTTPS 443 / HTTP 80（301 跳转）
   ▼
Nginx（可选，docker compose profile: nginx）
   ├─ /api/**  → server:18080（Go API）
   └─ /**      → web:3000（Nuxt SSR）
```

| 组件 | 镜像 / 构建 | 端口 | 数据挂载 |
| --- | --- | --- | --- |
| server | `server/Dockerfile`（多阶段 + 非 root 运行） | 18080（仅本机回环发布） | `./server/data`（SQLite）、`./server/content`（内容，只读）、`./server/uploads`（后台上传图片） |
| web | `web/Dockerfile`（`node .output/server/index.mjs`） | 3000（仅本机回环发布） | — |
| nginx | `nginx:1.27-alpine`（`--profile nginx`） | 80 / 443 | `deploy/nginx/nginx.conf`、证书目录 |

## 2. 环境变量

复制 `.env.example` 为 `.env`（不要提交到仓库），生产环境至少修改以下项：

| 变量 | 生产要求 | 说明 |
| --- | --- | --- |
| `APP_ENV` | `production` | 生产环境会强制校验密钥与管理员密码，不满足时服务拒绝启动 |
| `JWT_SECRET` | ≥ 16 位且非默认值 | 建议 `openssl rand -hex 32` 生成 |
| `ADMIN_USER` / `ADMIN_PASS` | 密码 ≥ 8 位且非默认值 | 仅首次建库时创建管理员；默认密码账号登录后会被要求强制改密 |
| `PORT` | 默认 `18080` | API 监听端口 |
| `DB_PATH` | 容器内固定 `/app/data/baldsquad.db` | SQLite 文件路径（`DB_DRIVER=sqlite` 时生效） |
| `DB_DRIVER` / `DATABASE_URL` | 默认 `sqlite` / 空 | 数据库类型；设为 `postgres` 时必须提供 PostgreSQL 连接串，见「PostgreSQL 部署与迁移」 |
| `CACHE_TTL` / `SLOW_SQL_MS` | 默认 `30` / `500` | 公开响应进程内缓存时间（秒，后台写操作自动失效）与慢 SQL 日志阈值（毫秒） |
| `IMAGE_MAX_WIDTH` / `IMAGE_QUALITY` / `CDN_BASE_URL` | 默认 `1600` / `82` / 空 | 上传图片自动压缩的最大宽度与质量；设置 CDN 域名后返回带前缀的图片 URL |
| `NUXT_PUBLIC_SITE_URL`（前端） | 建议生产域名 | canonical、Open Graph、`sitemap.xml` 与 `robots.txt` 使用的站点地址 |
| `CONTENT_DIR` | 容器内固定 `/app/content` | Markdown 教程内容目录 |
| `UPLOAD_DIR` | 默认 `uploads`（容器内 `/app/uploads`） | 后台图片上传目录，需持久化并纳入备份 |
| `UPLOAD_MAX_MB` | 默认 `5` | 单张图片大小上限（MB），支持 JPG / PNG / GIF / WebP |
| `RUN_TIMEOUT` / `RUN_CONCURRENCY` | 默认 `10` / `4` | 在线运行超时（秒）与并发上限；Docker 沙箱下编译型语言建议 `RUN_TIMEOUT=20` |
| `RUN_QUEUE_SIZE` / `RUN_QUEUE_TIMEOUT` | 默认 `16` / `10` | 运行任务等待队列长度与排队超时（秒），队列满或排队超时返回 429 |
| `RUNNER_MODE` | 默认 `local` | 运行器模式：`local` 本地子进程，`docker` 受限容器沙箱（公网推荐） |
| `RUNNER_MEMORY_MB` / `RUNNER_CPUS` / `RUNNER_PIDS_LIMIT` | 默认 `128` / `0.5` / `64` | Docker 沙箱资源限制；Go 至少 256MB、Java / Rust / C# 至少 512MB、Kotlin 至少 1024MB（内置覆盖） |
| `RUNNER_NETWORK` / `RUNNER_IMAGE_PREFIX` | 默认 `none` / `baldsquad-runner-` | Docker 沙箱网络模式与每语言镜像前缀 |
| `SENSITIVE_WORD_FILE` / `SENSITIVE_WORDS` | 默认 `config/sensitive_words.txt` / 空 | 评论敏感词词库文件（每行一个词，`#` 注释）与额外敏感词（逗号分隔），与内置词库合并生效 |
| `LOG_LEVEL` | `info` | `debug` / `info` / `warn` / `error`，输出 JSON 结构化日志 |

示例：

```bash
cat > .env <<'EOF'
APP_ENV=production
LOG_LEVEL=info
JWT_SECRET=please-change-to-a-long-random-secret
ADMIN_USER=admin
ADMIN_PASS=change-this-strong-password
RUN_TIMEOUT=10
RUN_CONCURRENCY=4
EOF
chmod 600 .env
```

## 3. 快速开始（Docker Compose）

前置条件：Docker 24+、Docker Compose v2、已安装 `sqlite3`（备份脚本建议）。

```bash
# 1) 准备配置
cp .env.example .env && vim .env

# 2) 构建并启动 server + web
docker compose up -d --build

# 3) 等待健康检查通过
docker compose ps
curl -fsS http://127.0.0.1:18080/api/health
# {"db":"ok","status":"ok","time":"..."}

# 4) 验证前端
curl -I http://127.0.0.1:3000/
```

> 网络受限环境可在 `.env` 中覆盖构建镜像源后重新构建：
> `GOPROXY=https://goproxy.cn,direct`、`NPM_REGISTRY=https://registry.npmmirror.com/`。

- 前端：`http://127.0.0.1:3000`（管理后台 `/admin`，默认管理员为 `.env` 中的 `ADMIN_USER` / `ADMIN_PASS`）
- API 健康检查：`GET /api/health`，数据库不可用时返回 503 且 `status=degraded`
- 在线代码运行：默认后端镜像不包含各语言运行时，`GET /api/run/languages` 会返回 `available: false`。公网环境请使用下文的 **Docker 沙箱运行器**；本地开发环境安装对应运行时（node / python3 / go / jdk + kotlinc / gcc / g++ / php / ruby / rustc / mcs + mono）后即可用 `RUNNER_MODE=local` 运行。

### 启用 Docker 沙箱代码运行器（公网推荐）

```bash
# 1) 构建每语言沙箱镜像（只需构建用到的语言，镜像前缀需与 RUNNER_IMAGE_PREFIX 一致）
bash deploy/runner/build.sh javascript python go
# 可选：BASE_IMAGE=... 覆盖基础镜像（内网镜像加速）

# 2) 使用带 docker CLI 的服务端镜像并挂载 docker.sock 启动
docker compose -f docker-compose.yml -f docker-compose.docker-runner.yml up -d --build

# 3) 验证可用语言与当前运行器
curl -fsS http://127.0.0.1:18080/api/run/languages
```

沙箱安全策略（见 `server/internal/runner/docker.go`）：

- 只读根文件系统（`--read-only`）+ 64MB 临时 `tmpfs`（`/tmp`，仅代码与编译产物）
- 网络禁用（`--network none`，可通过 `RUNNER_NETWORK` 调整但不建议）
- 资源限制：内存 / swap（`RUNNER_MEMORY_MB`，Go 256MB、Java / Rust / C# 512MB、Kotlin 1024MB 自动提升）、CPU（`RUNNER_CPUS`）、进程数（`RUNNER_PIDS_LIMIT`）
- 权限收紧：`--cap-drop ALL`、`--security-opt no-new-privileges`，镜像内以 UID 65534 运行
- 超时强杀：超时后杀掉 docker CLI 并 `docker rm -f` 清理容器
- 源码通过 stdin 传入容器，不在宿主机挂载任何目录；每次运行独立容器，运行结束即删除
- 支持的语言镜像（`deploy/runner/<语言>/Dockerfile`）：javascript、python、go、java、c、cpp、php、ruby、rust、kotlin、csharp
  - `rust`：`rust:1.83-slim`，`rustc --edition 2021` 直接编译运行
  - `kotlin`：`eclipse-temurin:21-jdk-alpine` + 构建时下载 Kotlin 2.0.21 编译器（可用构建参数 `KOTLIN_VERSION`、`KOTLIN_DOWNLOAD_URL`（内网/镜像地址）与 `BASE_IMAGE` 覆盖，例如 `KOTLIN_DOWNLOAD_URL=https://ghfast.top/https://github.com/JetBrains/kotlin/releases/download/v2.0.21/kotlin-compiler-2.0.21.zip bash deploy/runner/build.sh kotlin`），`kotlinc -include-runtime` 打包后 `java -jar` 运行
  - `csharp`：`mono:6.12` + `mono-mcs`，`mcs` 编译后 `mono` 运行（支持 C# 7 语法，不支持顶级语句）
  - Kotlin / C# 编译耗时较长，建议 `RUN_TIMEOUT=20`（Kotlin 首次冷启动可设为 30）

> 注意：挂载 `/var/run/docker.sock` 等价于授予宿主机 root 权限，请仅在需要在线运行功能的服务器上启用，并使用独立主机 / 非 root 部署账号；更高隔离需求可替换为 gVisor / Firecracker / Judge0。
> 后台「代码运行」页面可查看运行记录、各语言成功率与平均耗时，以及当前运行器模式。

### PostgreSQL 部署与迁移

默认使用 SQLite（单机、零依赖，开启 FTS5 全文检索）。多实例或更大并发场景可切换 PostgreSQL 16+：

```bash
# 1) 使用 PostgreSQL 覆盖配置启动（首次启动自动建表并同步 Markdown 内容）
docker compose -f docker-compose.yml -f docker-compose.postgres.yml up -d --build

# 2) 如需迁移现有 SQLite 数据（宿主机执行，可重复执行，已有行不会被覆盖）
DATABASE_URL='postgres://baldsquad:baldsquad@127.0.0.1:5432/baldsquad?sslmode=disable' \
SQLITE_PATH=../server/data/baldsquad.db \
bash deploy/scripts/migrate-to-postgres.sh
# 等价的原始命令：
# cd server && SQLITE_PATH=data/baldsquad.db DATABASE_URL='...' go run ./cmd/dbmigrate
```

- 迁移命令按依赖顺序复制所有表（保留原 ID），完成后自动校正 PostgreSQL 自增序列；重复执行不会产生重复数据
- SQLite 使用 FTS5 全文检索；PostgreSQL 模式下搜索自动降级为大小写不敏感的 `LIKE`（中文检索不受影响，如需更高性能可后续启用 `pg_trgm` 扩展）
- 数据备份：PostgreSQL 请使用 `pg_dump`，`deploy/scripts/backup.sh` 仅适用于 SQLite

### 性能：缓存、图片压缩与压测

- **响应缓存**：`GET /api/home`、`GET /api/categories`、`GET /api/search/hot`、`GET /api/seo/sitemap` 使用进程内 TTL 缓存（`CACHE_TTL` 秒）；任何后台写操作（内容 / 分类 / 课程 / 章节 / 路径 / 同步 / 导入）成功后立即失效缓存
- **图片压缩**：上传的 JPG / PNG 会自动按 `IMAGE_MAX_WIDTH` 等比缩放并按 `IMAGE_QUALITY` 重新编码，GIF / WebP 保持原样；`CDN_BASE_URL` 可让返回的图片 URL 指向 CDN（Nginx 已对 `/api/uploads/` 与 `/_nuxt/` 配置长缓存，见 `deploy/nginx/nginx.conf`）
- **索引补齐**：课程 / 章节 / 评论 / 学习记录 / 通知 / 学习路径等列表接口已建立组合索引；慢 SQL（超过 `SLOW_SQL_MS`）以 WARN 日志输出
- **压测**：安装 `hey`（`go install github.com/rakyll/hey@latest`）后执行：

```bash
BASE_URL=http://127.0.0.1:18080 CONCURRENCY=10 REQUESTS=200 bash deploy/scripts/loadtest.sh
```

  脚本依次压测 `/api/home`、`/api/courses`、`/api/courses/javascript`、`/api/search?q=变量`、`/api/paths`；验收参考：单机 SQLite + FTS5 下搜索接口 P95 应低于 200ms，首页等其他公开接口低于 100ms。

### SEO 配置

- 在 `.env` 中设置 `SITE_URL=https://你的域名`（前端运行时变量 `NUXT_PUBLIC_SITE_URL`），否则 canonical / OG / sitemap 会使用 `http://localhost:3000`
- 部署后可验证：`curl -s https://你的域名/robots.txt`、`curl -s https://你的域名/sitemap.xml`，以及课程页源码中的 `<link rel="canonical">` 与 `application/ld+json`
- 后台页面、个人中心、消息中心、登录 / 注册与搜索结果页均输出 `noindex, nofollow`；不存在的课程 / 章节 / 路径返回 404 状态码

### 角色权限与内容审核

- 角色：`student`（学员）/ `teacher`（教师）/ `assistant`（助教）/ `admin`（管理员），在后台「用户管理」中调整
- 管理员可在「课程管理」编辑课程时指定「归属教师」（教师 / 助教 / 管理员均可作为归属人）
- 教师与助教：只能看到并管理归属自己的课程；可新建 / 编辑章节、题目、版本与导出课程，但章节状态只能选择「草稿 / 审核中」，不能直接发布
- 内容审核：管理员在后台「内容审核」查看所有 `status=review` 的章节，可填写说明通过（直接发布）或填写意见退回（回到草稿，教师在章节编辑页看到审核意见）
- 教师修改已发布章节时，保存后会自动回到「审核中」，需管理员再次通过才会重新公开

### 站点设置、主题与多语言

- 后台「站点设置」可配置站点名称、简介、顶部公告、页脚文案与主题预设（经典蓝 / 森林绿 / 丁香紫 / 活力橙），保存后前台立即生效（缓存自动失效）
- 多站点部署：不同实例可设置不同的 `SITE_URL` / `.env`，并在各自后台设置独立的站点名称、公告与主题
- 界面语言：右上角 `EN / 中文` 按钮切换中英文（使用 `bs_lang` Cookie 记住选择）。前台页面、公共组件（课程卡片 / 测验 / 评论 / 笔记 / 错题本 / 打卡）、登录注册、学习中心、消息中心、错误页、开发者文档以及管理后台全部页面（数据概览 / 运营报表 / 运行记录 / 内容审核 / 课程与章节编辑 / 分类 / 路径 / 评论 / 用户 / 站点设置 / Webhooks）均已支持中英文；课程正文、评论、通知与后端返回的错误信息等内容仍以实际编写语言为准
- PWA：已提供 `manifest.webmanifest`、图标与 Service Worker（`web/public/sw.js`），生产构建自动注册；需 HTTPS 才能启用离线缓存，离线时已访问过的章节与课程目录可继续阅读，未缓存页面回退到 `/offline`

### 开放 API 与 Webhooks

- 个人访问令牌：登录后在「学习中心 → 开放 API」创建（`bs_` 前缀，仅创建时显示一次，最多 10 个），可用于脚本 / CI 调用接口：
  ```bash
  curl -H "Authorization: Bearer bs_xxx" https://你的域名/api/me/learning
  curl -H "X-API-Key: bs_xxx" https://你的域名/api/me/learning
  ```
  创建令牌时可选择权限范围（Scope），未指定默认 `read`：
  | Scope | 允许的操作 |
  | --- | --- |
  | `read` | 所有 GET / HEAD 读取请求与个人数据读取 |
  | `learning:write` | 学习进度、收藏、笔记、测验提交、通知已读、头像 |
  | `comment:write` | 发表与删除评论 |
  | `run:write` | 在线运行代码 |
  | `manage` | 访问 `/api/admin/**` 管理接口（仍受账号角色限制） |

  令牌最终权限 = 账号角色权限 ∩ 令牌 scope；缺少 scope 的请求返回 403 并提示缺少的 scope 名称。访问令牌不能修改密码、退出登录或管理访问令牌本身（返回 403）。撤销后立即失效；历史令牌（未记录 scope）保持通配权限。
- 开发者文档：公开页面 `/developers` 展示认证方式、Scope 说明、接口参考、curl / JS / Python 调用示例以及 Webhook 事件、验签与重试策略，页面数据来自 `GET /api/docs`
- Webhooks（管理员）：后台「Webhooks」配置回调地址与订阅事件（`user.registered`、`comment.created`、`comment.replied`、`chapter.published`、`chapter.completed`、`course.completed`、`quiz.submitted`），每次投递带请求头 `X-BaldSquad-Event` 与 `X-BaldSquad-Signature: sha256=HMAC-SHA256(secret, body)`，可在页面发送测试通知并查看最近投递状态
- Webhook 重试队列与投递日志：
  - 每次事件推送都会在 `webhook_deliveries` 表生成一条投递记录；投递失败后按指数退避自动重试（默认 30s 起步、每次翻倍、上限 1800s、最多 5 次），成功（2xx）即停止，达到上限标记为 `failed` 且不再自动重试
  - 后台 Webhooks 列表展示各回调的「待重试」数量；点击「投递日志」可按状态（待重试 / 成功 / 失败）筛选查看每次投递的事件、尝试次数、响应状态、耗时、错误信息与下次重试时间，并可「立即重试」（重置尝试次数并同步投递一次）
  - 相关环境变量：`WEBHOOK_MAX_ATTEMPTS`（默认 5）、`WEBHOOK_RETRY_BASE_SECONDS`（默认 30）、`WEBHOOK_RETRY_MAX_SECONDS`（默认 1800）、`WEBHOOK_TIMEOUT_SECONDS`（默认 5，单次请求超时）、`WEBHOOK_POLL_SECONDS`（默认 5，重试队列扫描间隔）
  - 回调地址长期不可用不会阻塞业务请求（投递在后台协程与队列中执行）；「发送测试」为同步测试，不进入自动重试队列
- Webhook 事件说明：`comment.replied` 仅回复评论时触发；`chapter.completed` / `course.completed` 在用户首次完成章节 / 完成课程全部已发布章节时触发；`course.completed` 要求课程至少有 1 个已发布章节；`quiz.submitted` 仅登录用户提交测验时触发（游客不触发）
- 目前开放 API 复用现有 REST 接口，Webhook 单次投递超时默认 5 秒

### 本地开发（非 Docker）

```bash
# 后端
cd server && go run .

# 前端（另开终端）
cd web && pnpm install && pnpm dev
```

## 4. Nginx + HTTPS

1. 准备证书目录（不进版本库）：

```bash
mkdir -p deploy/nginx/certbot/conf deploy/nginx/certbot/www
```

2. 首次签发证书（任选其一）：

```bash
# 方式 A：宿主机 certbot（standalone 占用 80 端口）
sudo certbot certonly --standalone -d example.com \
  --config-dir ./deploy/nginx/certbot/conf \
  --work-dir ./deploy/nginx/certbot/work \
  --logs-dir ./deploy/nginx/certbot/logs

# 方式 B：使用 certbot 官方镜像
docker run --rm -p 80:80 \
  -v "$PWD/deploy/nginx/certbot/conf:/etc/letsencrypt" \
  certbot/certbot certonly --standalone -d example.com \
  --cert-name baldsquad --agree-tos -m you@example.com
```

> `deploy/nginx/nginx.conf` 中的证书路径固定为 `/etc/letsencrypt/live/baldsquad/`，
> 请确保证书目录名为 `baldsquad`（`--cert-name baldsquad`），并把 `server_name _;` 改为你的域名。
> 使用方式 A 时同样建议加 `--cert-name baldsquad`，并保证目录结构为 `conf/live/baldsquad/`。

3. 启动带 Nginx 的组合：

```bash
docker compose --profile nginx up -d --build
docker compose ps
curl -I https://example.com/
```

Nginx 已内置：
- HTTP → HTTPS 301 跳转，`/.well-known/acme-challenge/` 保留用于证书续期（webroot）；
- Gzip 压缩（html/css/js/json/xml/svg）；
- `/api/**` 反向代理到 `server:18080`，透传 `X-Forwarded-For`、`X-Forwarded-Proto`、`X-Request-ID`；
- `/_nuxt/**` 静态产物缓存 7 天（immutable）。

4. 证书续期（建议 crontab）：

```bash
# 使用 webroot 续期并重载 nginx
0 3 * * * cd /opt/baldsquad && docker run --rm -v "$PWD/deploy/nginx/certbot/conf:/etc/letsencrypt" -v "$PWD/deploy/nginx/certbot/www:/var/www/certbot" certbot/certbot renew --webroot -w /var/www/certbot --quiet && docker compose --profile nginx exec nginx nginx -s reload
```

## 5. 升级与回滚

### 升级

```bash
git pull --ff-only

# 1) 先备份数据库（务必执行）
BACKUP_DIR=./backups RETENTION_DAYS=14 ./deploy/scripts/backup.sh

# 2) 构建新镜像并滚动重启
docker compose build server web
docker compose up -d server web

# 3) 验证
docker compose ps
curl -fsS http://127.0.0.1:18080/api/health
curl -I http://127.0.0.1:3000/
docker compose logs --tail=100 server
```

数据库表结构由 GORM `AutoMigrate` 在启动时自动迁移（当前版本均为向前兼容的新增表 / 新增列）。跨版本升级前请确认 `docs/ROADMAP.md` 或发布说明中是否包含破坏性变更。

### 回滚

```bash
# 1) 代码回滚到上一个可用提交
git log --oneline -5
git checkout <上一个可用提交>

# 2) 重新构建并启动
docker compose build server web
docker compose up -d server web

# 3) 如果新版本已写入不兼容的数据，按第 7 节恢复升级前的备份
docker compose stop server
./deploy/scripts/backup.sh                       # 可选：保留当前现场
cp backups/baldsquad-<升级前时间戳>.db server/data/baldsquad.db
rm -f server/data/baldsquad.db-wal server/data/baldsquad.db-shm
docker compose start server
curl -fsS http://127.0.0.1:18080/api/health
```

回滚完成后用 `git checkout main` 切回主分支，修复问题后再发布。

## 6. 日志与健康检查

- **结构化日志**：后端输出 JSON 行日志到标准输出，字段包含 `level`、`msg`、`request_id`、`method`、`path`、`status`、`latency_ms`、`ip`，登录用户会附带 `user_id`；panic 会被捕获并记录 `panic recovered` 日志。
- **请求链路**：服务会读取请求头 `X-Request-ID`（不存在则自动生成 8 字节十六进制 ID），并在响应头中回传；Nginx 已透传 `$request_id`，便于从访问日志定位到应用日志。
- **查看日志**：

```bash
docker compose logs -f server        # API 访问日志 / 错误日志
docker compose logs -f web           # Nuxt SSR 日志
docker compose logs -f nginx         # 反向代理日志
```

- **健康检查**：`GET /api/health` 返回 `{"status":"ok","db":"ok","time":"..."}`，数据库不可用时返回 503。Docker 镜像已配置 `HEALTHCHECK`，`docker compose ps` 可直接看到健康状态。

## 7. 备份与恢复

### 每日备份

`deploy/scripts/backup.sh` 使用 SQLite `.backup` 做一致性在线备份，备份完成后执行 `PRAGMA integrity_check`，并按保留天数清理旧文件。

```bash
# 手动执行
DB_PATH=./server/data/baldsquad.db BACKUP_DIR=./backups RETENTION_DAYS=14 ./deploy/scripts/backup.sh

# crontab：每天 03:30 备份，保留 14 天
30 3 * * * cd /opt/baldsquad && DB_PATH="$PWD/server/data/baldsquad.db" BACKUP_DIR="$PWD/backups" RETENTION_DAYS=14 ./deploy/scripts/backup.sh >> "$PWD/backups/backup.log" 2>&1
```

- 未安装 `sqlite3` 命令时脚本会退化为文件拷贝（仍会复制 `-wal` / `-shm`），建议正式环境安装 `sqlite3` 以获得一致性备份。
- 备份文件建议同步到异地（如对象存储、另一台服务器），防止单机磁盘损坏。
- 后台上传的图片位于 `server/uploads`（容器内 `/app/uploads`），请与 `server/data` 一起纳入定期备份，例如：
  `tar -czf backups/uploads-$(date +%Y%m%d).tar.gz -C server uploads`。

### 恢复演练（建议每月一次）

```bash
# 1) 停止后端，避免写入冲突
docker compose stop server

# 2) 保留当前数据库作为现场副本
cp server/data/baldsquad.db server/data/baldsquad.db.before-restore

# 3) 恢复到目标备份
cp backups/baldsquad-<时间戳>.db server/data/baldsquad.db
rm -f server/data/baldsquad.db-wal server/data/baldsquad.db-shm

# 4) 启动并验证
docker compose start server
curl -fsS http://127.0.0.1:18080/api/health
curl -fsS http://127.0.0.1:18080/api/home | head -c 200
```

验证清单：
1. `/api/health` 返回 `status=ok`；
2. 首页、课程详情、章节学习页可正常打开；
3. 管理员可登录并看到历史数据（用户、课程、章节、评论）；
4. 恢复演练完成后清理 `*.before-restore` 临时文件。
