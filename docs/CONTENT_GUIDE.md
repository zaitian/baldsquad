# BaldSquad 内容编写规范

> 适用对象：课程内容编写者、运营人员
> 相关文档：[README](../README.md) · [DEPLOY](./DEPLOY.md) · [ROADMAP](./ROADMAP.md)

本文档约定 `server/content` 目录的组织方式、frontmatter 字段、代码块与题目规范，以及发布前自检清单。按本规范编写的内容可以直接通过后台「同步 Markdown 内容」或启动服务时自动入库，并保证内容校验报告为 0 条问题。

## 1. 目录结构

```
server/content/
├─ <分类 slug>/
│  ├─ category.yaml              # 分类信息（必需）
│  └─ <课程 slug>/               # 课程目录（一个课程一个目录）
│     ├─ course.yaml             # 课程信息（必需）
│     ├─ 01-overview.md          # 第 1 章（课程介绍与学习目标）
│     ├─ 02-xxx.md               # 第 2 章
│     └─ ...
└─ ...
```

命名规则：

- 分类 slug / 课程 slug：小写字母、数字、短横线，例如 `frontend`、`typescript`、`restful-api`
- 章节文件名：`两位序号-章节标识.md`，例如 `01-overview.md`、`02-selectors.md`
  - 序号决定章节默认排序（也可用 frontmatter 的 `order` 覆盖）
  - 文件名去掉序号后的部分会转换为章节 slug（如 `02-selectors.md` → `selectors`）
- 每个课程目录下只放 `course.yaml` 与 `.md` 章节文件；其他 `.md` 文件也会被当成章节同步
- 目录名与课程 slug 必须全局唯一；同一课程内章节 slug 不能重复

当前分类：

| 分类 slug | 名称 | 说明 |
| --- | --- | --- |
| `frontend` | 前端开发 | HTML、CSS、JavaScript、TypeScript、Vue |
| `backend` | 后端开发 | Go、Python、Gin、RESTful API |
| `database` | 数据库 | SQL、MySQL、Redis |
| `tools` | 开发工具 | Git、Linux、Docker |

## 2. category.yaml 模板

```yaml
name: 前端开发
icon: 🎨
description: 从 HTML、CSS 到 JavaScript 与 Vue，循序渐进掌握前端开发。
sort: 1
```

| 字段 | 必填 | 说明 |
| --- | --- | --- |
| `name` | 是 | 分类名称，缺失会导致该分类被跳过并报错 |
| `icon` | 否 | emoji 图标，如 `🎨` |
| `description` | 否 | 分类简介，展示在首页分类卡片 |
| `sort` | 否 | 排序值，越小越靠前 |

## 3. course.yaml 模板

```yaml
title: TypeScript 入门
summary: 在 JavaScript 基础上引入静态类型系统，写出更可靠的代码。
cover: 📘                  # 可选：emoji 或 https:// 图片地址
level: beginner            # beginner / intermediate / advanced
tags:
  - TypeScript
  - 前端
sort: 5
```

| 字段 | 必填 | 说明 |
| --- | --- | --- |
| `title` | 是 | 课程标题，缺失会导致课程被跳过并报错 |
| `summary` | 建议 | 课程简介，用于卡片与课程页展示（对应“课程简介”） |
| `cover` | 否 | emoji 或 http(s) 封面图片地址，留空使用分类图标 |
| `level` | 否 | 难度：`beginner` / `intermediate` / `advanced`，默认 `beginner` |
| `tags` | 否 | 标签列表 |
| `sort` | 否 | 同分类内排序，越小越靠前 |

## 4. 章节 Markdown 模板

```markdown
---
title: 课程介绍与学习目标
summary: 了解本课程的学习目标与章节安排。
quiz:
  - question: 本课程主要学习什么内容？
    options:
      - "选项 A"
      - "选项 B"
      - "选项 C"
    answer: 0
    explanation: "选项 A 正确的原因。"
  - question: 第二道题题干？
    options:
      - "选项 A"
      - "选项 B"
    answer: 1
    explanation: "选项 B 正确的原因。"
---

正文从这里开始，使用标准 Markdown 编写。

## 一级小节

- 要点一
- 要点二
```

### Frontmatter 字段

| 字段 | 必填 | 说明 |
| --- | --- | --- |
| `title` | 是 | 章节标题，缺失会被校验拦截 |
| `summary` | 否 | 章节简介，展示在课程目录与搜索摘要 |
| `order` | 否 | 章节排序（默认取文件名序号） |
| `quiz` | 建议 | 随堂练习列表，**每章 1-3 道** |

### 写作约定

- 每门课程统一结构：第 1 章为「课程介绍与学习目标」，包含课程简介、学习目标、章节顺序；后续每章聚焦一个主题
- 每章正文使用 `##`、`###` 小节，页面会自动生成目录
- 每章至少 1 道、至多 3 道随堂练习；题目必须有 2 个及以上选项、正确答案索引从 0 开始、选项与解析不能为空
- frontmatter 中的文本值建议统一使用**双引号**包裹，特别是包含 `:`、`[`、`*`、`#` 等 YAML 特殊字符的题干与选项（例如选项 `[0, 4, 8]` 必须加引号）
- 每章结尾可给出下一章或相关课程的学习建议

## 5. 代码块规范

- 代码块必须标注语言，常用语言标识：`js`、`ts`、`html`、`css`、`vue`、`json`、`yaml`、`sql`、`go`、`python`、`bash`、`http`、`dockerfile`、`text`、`lua`
- 未知语言会被内容校验报告标记为「警告」
- 在线运行：在语言后追加 `run` 标记，例如：

````markdown
```js run
console.log("Hello, BaldSquad!");
```
````

- 目前支持在线运行的标记：`js` / `javascript` / `py` / `python` / `go` / `golang` / `java` / `c` / `cpp` / `c++` / `php` / `ruby` / `rb`；其他语言添加 `run` 会产生警告
- 代码示例保持简短、可直接运行，避免依赖外部网络或文件；输出使用 `console.log` / `print` / `fmt.Println` 等标准输出
- 服务器未安装对应运行时（或未构建对应沙箱镜像）时，前端仍显示运行按钮，点击后会提示「当前服务器未安装该语言的运行环境」
- 代码块内避免出现额外的三反引号（如需展示 Markdown 源码请使用四反引号包裹）

## 6. 配图与上传

- 后台章节编辑器中可直接**粘贴截图**、**拖拽图片**或点击「插入图片」上传
- 支持 JPG / PNG / GIF / WebP，单张大小受 `UPLOAD_MAX_MB` 限制（默认 5 MB）
- 上传成功后会生成 Markdown：`![图片名](/api/uploads/xxxx.png)`
- 图片保存在 `server/uploads`，请与数据库一起纳入备份
- 也可以在 Markdown 中直接使用外部图片地址，但需确认稳定可访问

## 7. 内容生产流程（后台）

1. 在「课程管理」中创建课程（或编写 `course.yaml` 后同步）
2. 进入「章节管理」新建章节，填写标题、Slug、简介、状态
3. 在章节编辑器中编写 Markdown，粘贴/拖拽配图，配置随堂练习
4. 状态流转：`draft`（草稿）→ `review`（审核中）→ `published`（已发布）；前台只展示已发布内容
5. 每次保存自动生成历史版本，可在「历史版本」中查看预览并回滚
6. 运营完成后可在「数据概览 → 同步 Markdown 内容」执行同步，查看校验报告

### 导入 / 导出

- 课程列表每行「导出」可下载单课程 zip 包（目录结构与 `server/content` 一致，包含 frontmatter 与题目）
- 「导入 Markdown 包」上传 zip 后按目录结构同步入库，并返回校验报告
- 导入会覆盖同 slug 课程/章节的标题、简介与内容，并按包内文件同步该课程章节

## 8. 发布前自检清单

- [ ] 分类 / 课程 / 章节的 slug 唯一，目录命名符合规范
- [ ] 每个 `category.yaml` 有 `name`，每个 `course.yaml` 有 `title`，每个章节 frontmatter 有 `title`
- [ ] 每章有 1-3 道练习，选项不少于 2 个，`answer` 索引有效，题干/选项/解析非空
- [ ] 代码块全部标注语言；使用 `run` 的代码块为受支持的可运行语言（js / python / go / java / c / cpp / php / ruby）
- [ ] 运行后台「同步 Markdown 内容」后校验报告为 0 条错误
- [ ] 浏览器打开课程页与章节页确认排版、目录、代码高亮与测验展示正常
- [ ] 封面上传/填写了合适的 emoji 或图片地址，简介无错别字
