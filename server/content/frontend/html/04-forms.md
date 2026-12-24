---
title: 表单与输入控件
summary: 使用 form、input、textarea、select 等控件收集用户输入，并掌握基础校验属性。
quiz:
  - question: "为了让点击文字也能聚焦到对应输入框，`<label>` 应该怎么关联 `<input>`？"
    options:
      - "label 的 for 属性等于 input 的 id"
      - "label 的 name 属性等于 input 的 name"
      - "两个标签相邻即可自动关联"
    answer: 0
    explanation: "使用 `<label for=\"username\">` 关联 `<input id=\"username\">`，可以扩大点击区域并提升无障碍体验。"
  - question: "哪个属性可以让输入框在不填写时阻止表单提交？"
    options:
      - "required"
      - "readonly"
      - "disabled"
    answer: 0
    explanation: "`required` 是浏览器原生的必填校验，未填写时提交会被拦截并提示。"
---

表单是网页收集用户信息的主要方式，登录、注册、搜索、评论都离不开表单。

## 表单容器

```html
<form action="/api/feedback" method="post">
  <label for="email">邮箱</label>
  <input id="email" name="email" type="email" placeholder="name@example.com" required />
  <button type="submit">提交</button>
</form>
```

- `action`：提交目标地址
- `method`：常用 `get`（参数拼在 URL）与 `post`（放在请求体）
- `required`、`placeholder`、`disabled`、`readonly`：常见状态与校验属性

## 常用输入类型

```html
<input type="text" name="username" />
<input type="password" name="password" />
<input type="email" name="email" />
<input type="number" name="age" min="1" max="120" />
<input type="url" name="website" />
<input type="date" name="birthday" />
<input type="file" name="avatar" accept="image/*" />
```

每个输入框都应该有 `name` 属性，否则提交时不会被包含在表单数据里。

## 选择类控件

```html
<label>
  <input type="radio" name="gender" value="male" checked /> 男
</label>
<label>
  <input type="radio" name="gender" value="female" /> 女
</label>

<label>
  <input type="checkbox" name="skills" value="html" /> HTML
</label>
<label>
  <input type="checkbox" name="skills" value="css" /> CSS
</label>

<label for="city">城市</label>
<select id="city" name="city">
  <option value="shanghai">上海</option>
  <option value="beijing">北京</option>
</select>
```

- 同名 `radio` 构成单选组，`checkbox` 可以多选
- `<select>` 的 `multiple` 可以让用户按住 Ctrl 多选

## 多行文本

```html
<label for="message">留言</label>
<textarea id="message" name="message" rows="4" maxlength="200" placeholder="请输入你的建议"></textarea>
```

## 表单校验提示

浏览器自带基础校验，也可以使用 CSS 伪类美化：

```css
input:invalid {
  border-color: #dc2626;
}
```

> 小提示：前端校验主要提升体验，真正的数据校验必须在后端接口重新执行。
