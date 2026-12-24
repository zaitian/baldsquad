---
title: 链接、图片与列表
summary: 学习超级链接、图片标签的使用方式，以及无序列表、有序列表和定义列表。
quiz:
  - question: "希望链接在新标签页打开，应该在 `<a>` 标签上添加什么属性？"
    options:
      - "target=\"_blank\""
      - "open=\"new\""
      - "href=\"blank\""
    answer: 0
    explanation: "`target=\"_blank\"` 让链接在新窗口或新标签页打开，通常还会搭配 `rel=\"noopener noreferrer\"`。"
  - question: "`<img>` 标签中用于描述图片内容的属性是？"
    options:
      - "alt"
      - "title"
      - "src"
    answer: 0
    explanation: "`alt` 是替代文本，图片加载失败或使用读屏软件时展示；`src` 是图片地址。"
---

链接让不同页面彼此相连，图片让内容更直观，列表则用于组织并列或有序的信息。

## 超链接 `<a>`

```html
<a href="https://developer.mozilla.org" target="_blank" rel="noopener noreferrer">MDN 文档</a>
<a href="/courses">站内课程列表</a>
<a href="#section-2">跳转到页面锚点</a>
<a href="mailto:hello@example.com">发送邮件</a>
```

- `href`：跳转目标，可以是完整地址、相对路径、锚点或邮件地址
- `target="_blank"`：在新标签页打开
- `rel="noopener noreferrer"`：防止新页面通过 `window.opener` 操控原页面，是安全实践

### 相对路径与绝对路径

| 写法 | 含义 |
| --- | --- |
| `/images/logo.png` | 从站点根目录开始 |
| `./images/logo.png` | 当前目录下的 images |
| `../docs/guide.html` | 上一级目录中的文件 |
| `https://cdn.example.com/a.png` | 完整 URL，常用于外部资源 |

## 图片 `<img>`

```html
<img src="/images/cover.png" alt="课程封面" width="320" height="180" loading="lazy" />
```

- `src`：图片地址
- `alt`：替代文本，**必须填写**，有利于无障碍与 SEO
- `width` / `height`：提前声明尺寸，减少页面加载时的布局抖动
- `loading="lazy"`：图片进入视口附近才加载，提升首屏性能

## 列表

```html
<ul>
  <li>HTML：结构</li>
  <li>CSS：样式</li>
  <li>JavaScript：交互</li>
</ul>

<ol>
  <li>安装编辑器</li>
  <li>创建 index.html</li>
  <li>用浏览器打开</li>
</ol>

<dl>
  <dt>标签</dt>
  <dd>用尖括号包围的关键字，用于描述内容结构。</dd>
  <dt>属性</dt>
  <dd>写在标签内部的键值对，用于补充配置信息。</dd>
</dl>
```

> 小提示：导航菜单通常使用 `<ul>` 嵌套 `<a>` 实现，既符合语义，也方便样式布局。
