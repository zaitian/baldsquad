# BaldSquad

BaldSquad 是一个类似「菜鸟教程」的在线编程学习平台，面向编程初学者：提供结构化的图文教程、可在线运行的代码示例、随堂测验、学习进度与笔记、评论讨论，以及完整的后台内容管理系统。

> 后续迭代计划见 [docs/ROADMAP.md](./docs/ROADMAP.md)。

## ✨ 功能特性

**学员端**
- 首页：课程分类、推荐课程、学习数据统计
- 分类 / 课程列表：按分类、难度筛选与分页
- 教程学习页：章节目录、Markdown 渲染、代码高亮、本页目录、上一篇 / 下一篇
- 在线运行代码：JavaScript、Python、Go、Java、C、C++、PHP、Ruby、Rust、Kotlin、C# 代码块可在浏览器中运行（按服务器可用运行时 / 沙箱镜像自动启用），带运行队列与并发限流
- 随堂测验：选择题作答、自动判分、答案解析，展示作答次数与历史最佳成绩、最近答题记录
- 学习路径：按路径（如「前端工程师入门」「Go 后端工程师入门」）连续学习多门课程，展示路径进度与下一步推荐，学习页标注本章在路径中的位置
- 学习增强：错题本（答错自动收集、支持重做与移除）、学习日历与连续学习天数打卡、笔记搜索 / 按课程分组 / 导出 Markdown、章节完成后推荐相关课程
- 学习记录：标记章节完成、收藏课程、记录个人笔记
- SEO：每页输出 canonical、Open Graph / Twitter 分享卡片与 JSON-LD（课程 Course、章节 Article、面包屑），提供 `/robots.txt` 与动态 `/sitemap.xml`，不存在的课程 / 章节返回真实 404 状态码
- 搜索：基于 SQLite FTS5 的中文全文检索，支持关键字高亮、按课程 / 章节类型与分类 / 难度筛选，展示搜索耗时与热门搜索词
- 评论问答：楼中楼多级回复、@回复与 @ 提及提醒、评论者头像（表情或上传图片）、删除自己的评论
- 消息通知：站内消息中心，接收回复提醒、@ 提及与管理员审核通知，支持已读 / 全部已读 / 删除与未读角标
- 个人中心：头像设置、学习进度、收藏、笔记、错题本、学习打卡、测验统计、开放 API 访问令牌（可选权限范围 Scope）
- 开发者文档：`/developers` 在线查看认证方式、权限范围、接口列表、多语言调用示例与 Webhook 事件、验签和重试策略
- 多语言 / PWA：中 / EN 界面切换（记住选择），前台页面、公共组件（课程卡片 / 测验 / 评论 / 笔记 / 错题本 / 打卡）、登录注册、学习中心（含开放 API 令牌）、消息中心、错误页、开发者文档与管理后台全部页面（概览 / 报表 / 运行记录 / 审核 / 课程章节编辑 / 分类 / 路径 / 评论 / 用户 / 站点设置 / Webhooks）均支持中英文；支持安装为应用与离线阅读已访问过的章节（Service Worker + 离线提示页）
- 站点主题：后台可配置站点名称、简介、顶部公告、页脚文案与 4 套主题配色预设

**管理后台（`/admin`）**
- 数据概览：用户 / 课程 / 章节 / 评论 / 运行次数 / 测验等统计与热门课程，同步后展示内容校验报告
- 运营报表：页面 PV/UV、学习页停留、代码运行次数、测验完成率趋势，课程完成率、章节流失点、搜索无结果词与热门搜索词，并支持导出 CSV
- 代码运行：运行记录（语言、状态、用户、代码与输出、耗时、运行器）、各语言与每日运行统计，支持按语言 / 状态 / 代码关键字筛选
- 角色与权限：学员 / 教师 / 助教 / 管理员；管理员可分配课程归属教师，教师与助教只能管理自己的课程且不能直接发布章节
- 内容审核：教师 / 助教提交「审核中」章节，管理员在「内容审核」中通过或填写意见退回
- 站点设置：站点名称、简介、公告、页脚与主题预设；Webhooks：订阅 7 类平台事件（用户注册、评论发表 / 回复、章节发布 / 完成、课程完成、测验提交）的 HTTP 回调管理，失败自动退避重试（指数退避 + 上限），表格内查看投递日志并支持手动重试
- 分类管理、课程管理、章节管理（Markdown 编辑器 + 实时预览 + 目录）
- 内容生产：图片粘贴 / 拖拽上传、章节 `草稿 / 审核中 / 已发布` 流转、历史版本查看与一键回滚
- 内容导入导出：单课程导出 zip、导入 Markdown 压缩包并输出校验报告
- 学习路径管理：路径增删改、路径内课程排序编排
- 列表筛选（分类、状态、关键字）与批量发布 / 草稿 / 删除
- 随堂练习题目管理（题干、选项、正确答案、解析）
- 评论管理（隐藏 / 显示 / 删除，隐藏与恢复会发送站内审核通知）
- 用户管理（角色调整、禁用 / 启用）
- 一键同步 `server/content` 下的 Markdown 教程内容

## 🧱 技术栈

| 模块 | 技术 |
| --- | --- |
| 后端 API | Go、Gin、GORM、SQLite（默认，FTS5 全文检索）或 PostgreSQL 16+、JWT、bcrypt |
| 数据库与性能 | SQLite / PostgreSQL 方言切换与迁移命令、进程内 TTL 缓存（后台写操作自动失效）、上传图片自动压缩、CDN 前缀、慢 SQL 日志与索引补齐 |
| SEO | 服务端渲染 meta、canonical、Open Graph / Twitter 卡片、JSON-LD（Course / Article / BreadcrumbList）、动态 `sitemap.xml` 与 `robots.txt` |
| 代码运行器 | 可切换：本地子进程（临时目录 + 超时）或 Docker 沙箱（只读文件系统、禁网、CPU / 内存 / 进程数限制、超时强杀），支持 JS / Python / Go / Java / C / C++ / PHP / Ruby / Rust / Kotlin / C# |
| 前端 | Nuxt 3（SSR）、Vue 3、Element Plus（后台）、markdown-it、highlight.js |
| 平台化 | 角色权限（教师 / 助教 / 管理员）+ 内容审核、站点配置与主题预设、轻量中英文 i18n、PWA（manifest + Service Worker 离线阅读）、开放 API（Scope 权限令牌 + 开发者文档）与 Webhooks（7 类事件 + 重试队列 + 投递日志） |
| 内容管理 | Markdown 文件 + YAML Frontmatter 同步入库，也支持后台在线编辑 |

## 📁 目录结构

```
BaldSquad/
├─ server/                     # Go 后端
│  ├─ main.go                  # 入口：初始化日志、数据库、同步内容、启动 HTTP 服务
│  ├─ Dockerfile               # 多阶段构建，非 root 运行
│  ├─ internal/
│  │  ├─ config/               # 环境变量配置
│  │  ├─ database/             # SQLite / GORM 初始化与迁移
│  │  ├─ models/               # 数据模型（用户、分类、课程、章节、题目、进度…）
│  │  ├─ middleware/           # JWT 认证、请求 ID、结构化日志、审计中间件
│  │  ├─ handlers/             # 路由与业务处理（前台 / 后台 API）
│  │  ├─ runner/               # 在线代码运行器
│  │  └─ syncer/               # Markdown 内容同步
│  ├─ content/                 # 教程内容（Markdown）
│  │  ├─ frontend/             # 分类 → 课程 → 章节
│  │  ├─ backend/
│  │  ├─ database/
│  │  └─ tools/
│  └─ data/                    # SQLite 数据库文件（自动生成，已 gitignore）
├─ web/                        # Nuxt 3 前端
│  ├─ pages/                   # 前台页面 + admin/ 后台页面
│  ├─ components/              # QuizPanel、CommentSection、NotePanel、CourseCard、StateBlock
│  ├─ composables/             # useApi / useAuth / useMarkdown / useValidation
│  ├─ layouts/                 # 前台默认布局（含移动端菜单）、后台布局
│  ├─ middleware/              # 登录校验、管理员校验
│  ├─ e2e/                     # Playwright 端到端冒烟
│  ├─ error.vue                # 统一错误 / 404 页面
│  ├─ Dockerfile               # Nuxt 生产镜像
│  └─ assets/css/main.css      # 全站样式（含移动端适配）
├─ deploy/
│  ├─ nginx/nginx.conf         # Nginx 反向代理 + HTTPS + Gzip
│  └─ scripts/backup.sh        # SQLite 定时备份脚本
├─ docker-compose.yml          # server + web +（可选）nginx
├─ docs/CONTENT_GUIDE.md       # 内容编写规范（目录、frontmatter、代码块、题目）
├─ docs/DEPLOY.md              # 部署、升级、回滚、备份恢复手册
├─ README.md
└─ .gitignore
```

## 🚀 快速开始

### 环境要求

- Go 1.25+（首次使用依赖时 Go 工具链会自动下载所需版本）
- Node.js 18+、pnpm 9+
- 可选：Node.js、Python、Go、Java、GCC/G++、PHP、Ruby、Rust、Kotlin、Mono（mcs/mono）运行环境（用于「在线运行代码」本地模式，缺失的语言会自动禁用）；生产环境推荐使用 Docker 沙箱模式（见「Docker 一键部署」与 [docs/DEPLOY.md](./docs/DEPLOY.md)）

### 1. 启动后端

```bash
cd server
go run .
```

首次启动会自动完成：
1. 创建 SQLite 数据库 `server/data/baldsquad.db`
2. 创建管理员账号：**`admin` / `admin123456`**（使用默认密码时登录后需尽快在「学习中心 → 账号安全」修改密码）
3. 同步 `server/content` 下的示例教程（4 个分类、16 门课程、77 个章节、133 道题目）

默认监听 `http://localhost:18080`（`8080` 可能与本机其他服务冲突，可通过 `PORT` 修改）。

常用环境变量（可参考 `.env.example`）：

| 变量 | 默认值 | 说明 |
| --- | --- | --- |
| `APP_ENV` | `development` | 运行环境；设为 `production` 时会强制校验密钥与管理密码 |
| `LOG_LEVEL` | `info` | 日志级别：`debug` / `info` / `warn` / `error`，后端输出 JSON 结构化日志 |
| `PORT` | `18080` | API 服务端口 |
| `DB_PATH` | `data/baldsquad.db` | SQLite 数据库路径（`DB_DRIVER=sqlite` 时生效） |
| `DB_DRIVER` | `sqlite` | 数据库类型：`sqlite` 或 `postgres`（设为 `postgres` 时必须提供 `DATABASE_URL`） |
| `DATABASE_URL` | 空 | PostgreSQL 连接串，例如 `postgres://user:pass@host:5432/baldsquad?sslmode=disable` |
| `CACHE_TTL` | `30` | 首页 / 分类 / 站点地图等公开响应的进程内缓存时间（秒），后台写操作会立即失效缓存 |
| `SLOW_SQL_MS` | `500` | 慢查询日志阈值（毫秒），慢 SQL 以 WARN 级别记录 |
| `IMAGE_MAX_WIDTH` / `IMAGE_QUALITY` | `1600` / `82` | 上传的 JPEG / PNG 图片最大宽度与压缩质量（自动等比缩放并重新编码） |
| `CDN_BASE_URL` | 空 | 可选 CDN 域名，设置后上传图片返回的 URL 会加上该前缀（如 `https://cdn.example.com`） |
| `JWT_SECRET` | `baldsquad-dev-secret-change-me` | JWT 签名密钥（生产环境必须设置为 ≥16 位且非默认值） |
| `CONTENT_DIR` | `content` | Markdown 内容目录 |
| `UPLOAD_DIR` | `uploads` | 后台图片上传目录（通过 `/api/uploads/:name` 访问） |
| `UPLOAD_MAX_MB` | `5` | 单张上传图片大小上限（MB），支持 JPG / PNG / GIF / WebP |
| `ADMIN_USER` / `ADMIN_PASS` | `admin` / `admin123456` | 初始管理员账号（仅首次创建时生效；生产环境密码须 ≥8 位且非默认值） |
| `RUN_TIMEOUT` | `10` | 代码运行超时时间（秒），Docker 编译型语言建议适当提高 |
| `RUN_CONCURRENCY` | `4` | 同时运行的代码任务上限 |
| `RUN_QUEUE_SIZE` | `16` | 运行任务等待队列长度，队列满时立即返回 429 |
| `RUN_QUEUE_TIMEOUT` | `10` | 任务排队等待上限（秒），超时返回 429 |
| `RUNNER_MODE` | `local` | 运行器模式：`local` 本地子进程 / `docker` Docker 沙箱 |
| `RUNNER_MEMORY_MB` / `RUNNER_CPUS` / `RUNNER_PIDS_LIMIT` | `128` / `0.5` / `64` | Docker 沙箱资源限制（内存 MB、CPU 核数、进程数上限；Go 至少 256MB，Java / Rust / C# 至少 512MB，Kotlin 至少 1024MB） |
| `RUNNER_NETWORK` | `none` | Docker 沙箱网络模式，默认 `none` 禁用网络 |
| `RUNNER_IMAGE_PREFIX` | `baldsquad-runner-` | 每语言沙箱镜像前缀（镜像名 `<前缀><语言>:latest`） |
| `SENSITIVE_WORD_FILE` | `config/sensitive_words.txt` | 评论敏感词词库文件（每行一个词，`#` 注释，文件不存在时仅用内置词库） |
| `SENSITIVE_WORDS` | 空 | 额外评论敏感词（逗号分隔），与内置词库、词库文件合并生效 |
| `WEBHOOK_MAX_ATTEMPTS` | `5` | Webhook 单条投递最大尝试次数（含首次投递），超过后标记为 `failed` |
| `WEBHOOK_RETRY_BASE_SECONDS` | `30` | Webhook 失败重试的初始退避时间（秒），每次失败翻倍 |
| `WEBHOOK_RETRY_MAX_SECONDS` | `1800` | Webhook 重试退避上限（秒） |
| `WEBHOOK_TIMEOUT_SECONDS` | `5` | Webhook 单次投递的 HTTP 超时时间（秒） |
| `WEBHOOK_POLL_SECONDS` | `5` | 后台重试队列扫描间隔（秒） |
| `NUXT_PUBLIC_SITE_URL` | `http://localhost:3000` | 前端公开访问地址（生产环境请设置为正式域名），用于 canonical、OG 卡片、sitemap 与 robots.txt；使用 docker-compose 时通过 `.env` 中的 `SITE_URL` 传入 |

### 2. 启动前端

```bash
cd web
pnpm install
pnpm dev
```

访问 `http://localhost:3000`，管理后台入口 `http://localhost:3000/admin`。

前端通过 Nuxt Nitro 将 `/api/**` 代理到后端，默认代理目标为 `http://127.0.0.1:18080`；如后端端口不同，可设置环境变量 `API_PROXY_TARGET` 后重启前端。

### 3. 生产构建

```bash
# 后端
cd server
go build -o baldsquad-server.exe .    # Windows（Linux/macOS 去掉 .exe）
./baldsquad-server.exe

# 前端
cd web
pnpm build
node .output/server/index.mjs         # 默认 3000 端口，可通过 PORT 指定
```

### 4. Docker 一键部署（推荐）

```bash
cp .env.example .env                  # 生产环境修改 APP_ENV=production 及密钥、管理员密码
docker compose up -d --build          # 启动 server + web
docker compose --profile nginx up -d  # 可选：启用 Nginx（HTTPS / Gzip / 反向代理）
```

**启用 Docker 沙箱运行代码（公网推荐）**：

```bash
bash deploy/runner/build.sh                                           # 构建每语言沙箱镜像（可传语言名只构建部分）
docker compose -f docker-compose.yml -f docker-compose.docker-runner.yml up -d --build
```

- 沙箱容器默认参数：只读根文件系统、临时 `tmpfs`、`--network none`、`--cap-drop ALL`、`--security-opt no-new-privileges`、内存 / CPU / 进程数限制、超时强杀并清理容器
- 源码通过 stdin 传入容器，不在宿主机挂载任何目录；Go 镜像内置预热的只读编译缓存，编译型语言也可在秒级完成
- 语言镜像说明：`rust` 基于 `rust:1.83-slim`，`kotlin` 基于 `eclipse-temurin:21-jdk-alpine` 并在构建时下载 Kotlin 编译器（可通过 `KOTLIN_VERSION` / `KOTLIN_DOWNLOAD_URL`（下载加速镜像）/ `BASE_IMAGE` 构建参数覆盖），`csharp` 基于 `mono:6.12`（`mcs` 编译 + `mono` 运行，支持 C# 7 语法）；Kotlin / C# 首次编译较慢，建议将 `RUN_TIMEOUT` 提高到 20-30 秒
- 启用 `docker-compose.docker-runner.yml` 会挂载 `/var/run/docker.sock`（等价于宿主机 root 权限），请仅在需要沙箱的服务器上启用，并配合非 root 账号与独立主机

**使用 PostgreSQL（可选）**：

```bash
docker compose -f docker-compose.yml -f docker-compose.postgres.yml up -d --build
# 如需把现有 SQLite 数据迁移到 PostgreSQL：
DATABASE_URL='postgres://baldsquad:baldsquad@127.0.0.1:5432/baldsquad?sslmode=disable' \
  bash deploy/scripts/migrate-to-postgres.sh
```

> 说明：SQLite 模式使用 FTS5 全文检索；切换到 PostgreSQL 后搜索自动降级为大小写不敏感的 `LIKE`（可使用 `pg_trgm` 等后续优化）。更多细节见 [docs/DEPLOY.md](./docs/DEPLOY.md)。

- 健康检查：`GET /api/health`（数据库不可用时返回 503）
- 结构化日志：后端输出 JSON 日志，含 `request_id` / `status` / `latency_ms` 等字段
- 备份脚本：`deploy/scripts/backup.sh`（SQLite `.backup` + 完整性校验 + 保留天数清理）

完整部署、Nginx + HTTPS（certbot）、升级、回滚、备份恢复演练见 [docs/DEPLOY.md](./docs/DEPLOY.md)。

## ✍️ 编写教程内容

在 `server/content/<分类 slug>/<课程 slug>/` 下按如下结构组织（完整规范、frontmatter 校验规则与发布前自检清单见 [docs/CONTENT_GUIDE.md](./docs/CONTENT_GUIDE.md)）：

```
content/
└─ frontend/                         # 分类目录（slug）
   ├─ category.yaml                  # 分类信息
   └─ javascript/                    # 课程目录（slug）
      ├─ course.yaml                 # 课程信息
      ├─ 01-javascript-intro.md      # 章节（文件名前缀决定排序）
      └─ 02-variables.md
```

`category.yaml` 示例：

```yaml
name: 前端开发
icon: 🎨
description: 从 JavaScript 基础到 Vue 等现代框架。
sort: 1
```

`course.yaml` 示例：

```yaml
title: JavaScript 入门教程
summary: 零基础学习 JavaScript 核心语法。
level: beginner        # beginner / intermediate / advanced
tags: [JavaScript, 前端]
sort: 1
```

章节 Markdown 使用 Frontmatter 定义标题、简介和随堂练习：

````markdown
---
title: 变量与数据类型
summary: 掌握 let、const 以及常见数据类型。
quiz:
  - question: 下列哪个关键字声明的变量可以重新赋值？
    options:
      - const
      - let
      - final
    answer: 1
    explanation: let 声明的变量可以重新赋值。
---

## 变量声明

正文内容…

```js run
console.log("Hello, BaldSquad!");
```
````

**在线运行代码**：在代码块语言后加上 `run` 即可在教程页显示「运行」按钮，例如 `js run`、`python run`、`go run`、`rust run`、`kotlin run`、`csharp run`；支持的可运行语言标记为 `js` / `javascript` / `py` / `python` / `go` / `golang` / `java` / `c` / `cpp` / `c++` / `php` / `ruby` / `rb` / `rust` / `rs` / `kotlin` / `kt` / `kts` / `csharp` / `cs` / `c#`。

修改内容后，重启后端会自动同步，也可以在后台「数据概览 → 同步 Markdown 内容」或调用 `POST /api/admin/sync-content` 手动同步。同步规则：按分类 / 课程 / 章节 slug 进行更新，不存在的文件对应的章节会被移除，后台手动创建的课程与章节不受影响。

## 🔌 API 概览

所有接口以 `/api` 为前缀，认证方式为请求头 `Authorization: Bearer <token>`。

| 分类 | 接口 |
| --- | --- |
| 健康检查 | `GET /health`（返回服务与数据库状态） |
| 开发者元数据 | `GET /docs`（返回权限范围、Webhook 事件与重试策略元数据，供 `/developers` 文档页使用） |
| 认证 | `POST /auth/register`、`POST /auth/login`、`POST /auth/logout`、`POST /auth/password`、`GET /auth/me` |
| 内容（公开） | `GET /home`、`GET /categories`、`GET /courses`、`GET /courses/:slug`、`GET /courses/:slug/chapters/:chapterSlug`、`GET /search?q=&type=&category=&level=`、`GET /search/hot`、`GET /seo/sitemap`、`GET /site/config` |
| SEO（前端路由） | `GET /robots.txt`、`GET /sitemap.xml`（由 Nuxt 服务端路由动态生成） |
| 学习 | `POST /chapters/:id/progress`、`POST /courses/:id/favorite`、`GET/POST /chapters/:id/note`、`GET /me/learning` |
| 头像与消息（需登录） | `PUT /me/avatar`、`POST /me/avatar/upload`、`GET /me/notifications`、`GET /me/notifications/unread-count`、`POST /me/notifications/:id/read`、`POST /me/notifications/read-all`、`DELETE /me/notifications/:id` |
| 开放 API 令牌（需登录） | `GET/POST /me/tokens`、`DELETE /me/tokens/:id`（令牌用于 `Authorization: Bearer bs_...` 或 `X-API-Key`；创建时可选 scope：`read`、`learning:write`、`comment:write`、`run:write`、`manage`，默认只读；权限 = 账号角色 ∩ scope） |
| 内容管理（教师 / 助教 / 管理员） | `/admin/courses`、`/admin/courses/:id/chapters`、`/admin/chapters/:id`、`/admin/chapters/:id/quizzes`、`/admin/chapters/:id/versions`、`/admin/courses/:id/export`、`/admin/uploads`（教师 / 助教仅限归属自己的课程，且不能直接发布章节） |
| 内容审核（需管理员） | `GET /admin/review/chapters`、`POST /admin/review/chapters/:id/approve`、`POST /admin/review/chapters/:id/reject`、`GET /admin/teachers` |
| 站点与 Webhooks（需管理员） | `GET/PUT /admin/site/config`、`GET/POST /admin/webhooks`、`PUT/DELETE /admin/webhooks/:id`、`POST /admin/webhooks/:id/test`、`GET /admin/webhooks/:id/deliveries?page=&page_size=&status=`、`POST /admin/webhooks/:id/deliveries/:did/retry` |
| 学习路径（公开） | `GET /paths`、`GET /paths/:slug`（首次启动自动创建「前端工程师入门」「Go 后端工程师入门」示例路径） |
| 学习增强（需登录） | `GET /me/wrong-questions`、`DELETE /me/wrong-questions/:id`、`GET /me/notes?keyword=`、`GET /me/notes/export`、`GET /me/calendar?days=70` |
| 测验 | `POST /quizzes/submit` |
| 评论 | `GET/POST /chapters/:id/comments`（支持楼中楼与 `@用户名` 提及）、`DELETE /comments/:id`（级联删除回复） |
| 代码运行 | `GET /run/languages`（返回语言目录、可用性与当前运行器）、`POST /run` |
| 运行记录（需管理员） | `GET /admin/runs?page=&language=&status=&keyword=`、`GET /admin/runs/stats?days=7` |
| 后台（需管理员） | `/admin/stats`、`/admin/categories`、`/admin/courses`、`/admin/chapters/:id`、`/admin/chapters/:id/quizzes`、`/admin/comments`、`/admin/users`、`/admin/sync-content` |
| 内容生产（需管理员） | `POST /admin/uploads`、`GET /uploads/:name`、`GET /admin/chapters/:id/versions`、`POST /admin/chapters/:id/versions/:vid/restore`、`GET /admin/courses/:id/export`、`POST /admin/import-content`、`POST /admin/batch/courses`、`POST /admin/batch/chapters` |
| 访问埋点（公开） | `POST /analytics/pageview`、`POST /analytics/dwell`、`POST /analytics/quiz-start`（搜索、测验提交、代码运行由对应接口自动记录） |
| 运营报表（需管理员） | `GET /admin/analytics/overview?days=7`、`GET /admin/analytics/content?days=30`、`GET /admin/analytics/export?type=overview\|courses\|dropoff\|search\|hot_search&days=7` |
| 学习路径管理（需管理员） | `GET/POST /admin/paths`、`GET/PUT/DELETE /admin/paths/:id`、`PUT /admin/paths/:id/courses` |

## 🧪 测试与 CI

```bash
# 后端：静态检查 + 单元/集成测试
cd server
go vet ./...
go test ./...

# 前端：类型检查 + 生产构建
cd web
pnpm typecheck
pnpm build

# 前端：端到端冒烟（自动启动后端 + 前端；首次需安装浏览器）
cd web
pnpm e2e:install
pnpm e2e
```

仓库已配置 GitHub Actions（[.github/workflows/ci.yml](./.github/workflows/ci.yml)），在 push / pull request 时自动执行以上检查（含 Playwright 端到端冒烟）。

## ⚠️ 安全提示

- 在线代码运行器默认使用**本地子进程 + 临时目录 + 超时限制**，适合本地开发与内网演示；公网部署请切换到 Docker 沙箱模式（`RUNNER_MODE=docker`，见「Docker 一键部署」），沙箱已默认只读文件系统、禁网、丢弃全部 capability 并限制 CPU / 内存 / 进程数。更高隔离等级可进一步替换为 gVisor / Firecracker / Judge0。
- 生产环境请设置 `APP_ENV=production`，并通过环境变量修改 `JWT_SECRET` 与 `ADMIN_PASS`，同时为管理后台配置 HTTPS；配置不满足要求时服务会拒绝启动。
- 登录接口已按「IP + 账号」限制失败次数（5 次失败锁定 5 分钟）；退出登录或修改密码会使旧 Token 立即失效（基于 TokenVersion）。
- 后台写操作会记录到 `admin_logs` 表，便于审计。
- 评论 / 笔记在后端会做长度、控制字符与危险 HTML 标签校验（前端仍以纯文本渲染）；注册邮箱会校验格式。
- 后端日志默认输出 JSON 并透传 `X-Request-ID` 请求头，便于与 Nginx 访问日志串联排查。
- 访问统计使用匿名访客标识 Cookie（`bs_vid`）记录 PV/UV 与学习行为，不采集浏览器指纹等敏感信息；埋点失败不会影响正常的业务请求。
