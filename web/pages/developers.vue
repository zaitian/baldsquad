<script setup lang="ts">
const { api } = useApi()

const { data: docs, error } = await useAsyncData('developer-docs', () => api<any>('/docs'))

const scopes = computed<any[]>(() => docs.value?.scopes || [])
const webhookEvents = computed<any[]>(() => docs.value?.webhook_events || [])
const webhookRetry = computed<any>(() => docs.value?.webhook_retry || { max_attempts: 5, retry_base_seconds: 30, retry_max_seconds: 1800, timeout_seconds: 5 })

interface EndpointRow {
  method: string
  path: string
  scope: string
  note: string
}

const endpointGroups: Array<{ title: string; rows: EndpointRow[] }> = [
  {
    title: '公共接口（无需令牌也可访问）',
    rows: [
      { method: 'GET', path: '/api/health', scope: '公开', note: '服务与数据库健康检查' },
      { method: 'GET', path: '/api/docs', scope: '公开', note: '获取权限范围与 Webhook 事件元数据（即本页数据来源）' },
      { method: 'GET', path: '/api/home', scope: 'read', note: '首页推荐内容' },
      { method: 'GET', path: '/api/categories', scope: 'read', note: '分类列表' },
      { method: 'GET', path: '/api/courses', scope: 'read', note: '课程列表，支持分类 / 难度 / 关键字筛选' },
      { method: 'GET', path: '/api/courses/:slug', scope: 'read', note: '课程详情与章节目录' },
      { method: 'GET', path: '/api/courses/:slug/chapters/:chapterSlug', scope: 'read', note: '章节正文与随堂练习' },
      { method: 'GET', path: '/api/search', scope: 'read', note: '全文搜索（FTS5 / LIKE）' },
      { method: 'GET', path: '/api/paths', scope: 'read', note: '学习路径列表与详情 /paths/:slug' },
      { method: 'GET', path: '/api/site/config', scope: '公开', note: '站点名称、公告、主题等配置' }
    ]
  },
  {
    title: '个人学习与社区',
    rows: [
      { method: 'GET', path: '/api/auth/me', scope: 'read', note: '当前账号信息' },
      { method: 'GET', path: '/api/me/learning', scope: 'read', note: '学习进度、收藏、笔记与统计' },
      { method: 'GET', path: '/api/me/notes', scope: 'read', note: '笔记列表，支持关键字搜索与导出 /export' },
      { method: 'GET', path: '/api/me/calendar', scope: 'read', note: '学习打卡日历与连续天数' },
      { method: 'GET', path: '/api/me/wrong-questions', scope: 'read', note: '错题本' },
      { method: 'GET', path: '/api/me/notifications', scope: 'read', note: '站内消息通知' },
      { method: 'POST', path: '/api/chapters/:id/progress', scope: 'learning:write', note: '标记章节完成 / 取消完成' },
      { method: 'POST', path: '/api/chapters/:id/note', scope: 'learning:write', note: '保存章节笔记' },
      { method: 'POST', path: '/api/courses/:id/favorite', scope: 'learning:write', note: '收藏 / 取消收藏课程' },
      { method: 'POST', path: '/api/quizzes/submit', scope: 'learning:write', note: '提交随堂测验答案' },
      { method: 'POST', path: '/api/me/notifications/:id/read', scope: 'learning:write', note: '标记通知已读 / 全部已读' },
      { method: 'POST', path: '/api/chapters/:id/comments', scope: 'comment:write', note: '发表评论或回复（支持 @提及）' },
      { method: 'DELETE', path: '/api/comments/:id', scope: 'comment:write', note: '删除自己的评论' },
      { method: 'POST', path: '/api/run', scope: 'run:write', note: '在线运行代码（受运行器并发 / 超时限制）' },
      { method: 'GET/POST/DELETE', path: '/api/me/tokens', scope: '仅登录会话', note: '访问令牌不能管理令牌、修改密码或退出登录' }
    ]
  },
  {
    title: '内容管理与后台（scope = manage，且受账号角色限制）',
    rows: [
      { method: 'GET', path: '/api/admin/stats', scope: 'manage', note: '数据概览' },
      { method: 'GET/POST/PUT/DELETE', path: '/api/admin/courses', scope: 'manage', note: '课程管理（教师 / 助教仅能管理归属自己的课程）' },
      { method: 'GET/PUT/DELETE', path: '/api/admin/chapters/:id', scope: 'manage', note: '章节、题目与版本管理' },
      { method: 'GET', path: '/api/admin/comments', scope: 'manage', note: '评论管理（隐藏 / 删除）' },
      { method: 'GET', path: '/api/admin/users', scope: 'manage', note: '用户管理（仅管理员）' },
      { method: 'GET', path: '/api/admin/runs', scope: 'manage', note: '代码运行记录与统计 /runs/stats' },
      { method: 'GET', path: '/api/admin/analytics/overview', scope: 'manage', note: '运营报表与 CSV 导出 /analytics/export' },
      { method: 'GET/POST/PUT/DELETE', path: '/api/admin/webhooks', scope: 'manage', note: 'Webhook 管理；投递日志 /:id/deliveries 与手动重试 /:id/deliveries/:did/retry' }
    ]
  }
]

function methodClass(method: string) {
  if (method.startsWith('GET')) return 'dev-method dev-method-get'
  if (method.startsWith('POST')) return 'dev-method dev-method-post'
  if (method.startsWith('PUT') || method.startsWith('DELETE')) return 'dev-method dev-method-write'
  return 'dev-method'
}

useSeo({
  title: '开发者文档 - BaldSquad 开放 API 与 Webhooks',
  description: 'BaldSquad 开放 API 文档：个人访问令牌与权限范围、接口列表、curl / JavaScript / Python 调用示例，以及 Webhook 事件、签名验签与重试策略。',
  path: '/developers'
})
</script>

<template>
  <div class="container section dev-page">
    <header class="dev-hero">
      <h1>开发者文档</h1>
      <p class="muted">
        使用个人访问令牌调用 BaldSquad 开放 API，或通过 Webhook 订阅平台事件。所有接口以 <code>/api</code> 为前缀，响应均为 JSON。
      </p>
      <div class="dev-hero-actions">
        <NuxtLink to="/me" class="btn btn-primary btn-sm">创建访问令牌</NuxtLink>
        <NuxtLink to="/admin/webhooks" class="btn btn-outline btn-sm">管理 Webhooks</NuxtLink>
      </div>
    </header>

    <StateBlock v-if="error" type="error" title="文档数据加载失败" description="请稍后刷新页面重试">
      <template #action>
        <button class="btn btn-outline" @click="refreshNuxtData('developer-docs')">重新加载</button>
      </template>
    </StateBlock>

    <template v-else>
      <section id="auth" class="panel dev-card">
        <div class="panel-head">
          <span>🔐 认证方式</span>
        </div>
        <div class="panel-body">
          <p class="small">
            网页端使用登录后的 JWT。脚本、CI 或第三方工具请使用<strong>个人访问令牌</strong>（以 <code>bs_</code> 开头，在
            <NuxtLink to="/me">学习中心 → 开放 API</NuxtLink> 创建，明文仅展示一次）：
          </p>
          <pre class="dev-code"><code># Bearer 方式
curl -H "Authorization: Bearer bs_xxxxxxxx" http://localhost:18080/api/me/learning

# X-API-Key 方式
curl -H "X-API-Key: bs_xxxxxxxx" http://localhost:18080/api/me/learning</code></pre>
          <ul class="dev-list small">
            <li>令牌权限 = 账号角色权限 ∩ 令牌所选 scope，遵循最小权限原则。</li>
            <li>每个账号最多 10 个令牌，可随时撤销，撤销后立即失效。</li>
            <li>访问令牌不能用于修改密码、退出登录或管理访问令牌本身，这些操作只能使用网页登录会话。</li>
            <li>请勿在浏览器前端代码或公开仓库中暴露令牌。</li>
          </ul>
        </div>
      </section>

      <section id="scopes" class="panel dev-card">
        <div class="panel-head">
          <span>🎯 权限范围（Scopes）</span>
          <span class="muted small">创建令牌时未指定则默认 <code>read</code></span>
        </div>
        <div class="panel-body">
          <div class="dev-table-wrap">
            <table class="dev-table">
              <thead>
                <tr>
                  <th>Scope</th>
                  <th>说明</th>
                  <th>默认</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="scope in scopes" :key="scope.id">
                  <td><code>{{ scope.id }}</code></td>
                  <td>{{ scope.description }}</td>
                  <td>{{ scope.default ? '是' : '否' }}</td>
                </tr>
              </tbody>
            </table>
          </div>
          <p class="muted small" style="margin-top: 8px">
            缺少所需 scope 的令牌请求会返回 <code>403</code>，错误信息会提示缺少的权限名称（例如 <code>访问令牌缺少权限：learning:write</code>）。历史创建的令牌（未记录 scope）保持通配权限。
          </p>
        </div>
      </section>

      <section id="endpoints" class="panel dev-card">
        <div class="panel-head">
          <span>📚 接口参考</span>
          <span class="muted small">完整参数可参考 README 与在线接口</span>
        </div>
        <div class="panel-body">
          <div v-for="group in endpointGroups" :key="group.title" class="dev-endpoint-group">
            <h3 class="dev-endpoint-title">{{ group.title }}</h3>
            <div class="dev-table-wrap">
              <table class="dev-table">
                <thead>
                  <tr>
                    <th style="width: 150px">方法与路径</th>
                    <th style="width: 130px">所需 Scope</th>
                    <th>说明</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="row in group.rows" :key="row.method + row.path">
                    <td>
                      <span :class="methodClass(row.method)">{{ row.method }}</span>
                      <code class="dev-path">{{ row.path }}</code>
                    </td>
                    <td><code>{{ row.scope }}</code></td>
                    <td>{{ row.note }}</td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>
        </div>
      </section>

      <section id="examples" class="panel dev-card">
        <div class="panel-head">
          <span>🧪 调用示例</span>
        </div>
        <div class="panel-body">
          <h3 class="dev-endpoint-title">JavaScript / TypeScript</h3>
          <pre class="dev-code"><code>const res = await fetch('http://localhost:18080/api/chapters/12/progress', {
  method: 'POST',
  headers: {
    'Content-Type': 'application/json',
    Authorization: `Bearer ${process.env.BALDSQUAD_TOKEN}`
  },
  body: JSON.stringify({ completed: true })
})
const data = await res.json()</code></pre>

          <h3 class="dev-endpoint-title">Python</h3>
          <pre class="dev-code"><code>import os, requests

resp = requests.get(
    "http://localhost:18080/api/me/learning",
    headers={"X-API-Key": os.environ["BALDSQUAD_TOKEN"]},
    timeout=10,
)
resp.raise_for_status()
print(resp.json())</code></pre>

          <h3 class="dev-endpoint-title">发布评论（需要 comment:write）</h3>
          <pre class="dev-code"><code>curl -X POST http://localhost:18080/api/chapters/12/comments \
  -H "Authorization: Bearer bs_xxxxxxxx" \
  -H "Content-Type: application/json" \
  -d '{"content":"来自开放 API 的评论"}'</code></pre>
        </div>
      </section>

      <section id="webhooks" class="panel dev-card">
        <div class="panel-head">
          <span>🔔 Webhooks</span>
          <span class="muted small">管理员在后台「Webhooks」配置回调地址与订阅事件</span>
        </div>
        <div class="panel-body">
          <h3 class="dev-endpoint-title">支持的事件</h3>
          <div class="dev-table-wrap">
            <table class="dev-table">
              <thead>
                <tr>
                  <th style="width: 200px">事件</th>
                  <th>触发时机</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="item in webhookEvents" :key="item.event">
                  <td><code>{{ item.event }}</code></td>
                  <td>{{ item.description }}</td>
                </tr>
              </tbody>
            </table>
          </div>

          <h3 class="dev-endpoint-title">请求格式与验签</h3>
          <p class="small">
            事件发生时平台会向你的回调地址发送 <code>POST</code> JSON 请求，请求体结构为
            <code>{ "event": "...", "timestamp": "...", "data": { ... } }</code>，并携带以下请求头：
          </p>
          <ul class="dev-list small">
            <li><code>X-BaldSquad-Event</code>：事件名称，例如 <code>chapter.published</code></li>
            <li><code>X-BaldSquad-Signature</code>：<code>sha256=HMAC-SHA256(secret, 原始请求体)</code>，secret 即后台配置的签名密钥</li>
            <li><code>User-Agent</code>：<code>BaldSquad-Webhook/1.0</code></li>
          </ul>
          <pre class="dev-code"><code>// Node.js 验签示例
import crypto from 'node:crypto'

function verify(rawBody, signatureHeader, secret) {
  const expected = 'sha256=' + crypto.createHmac('sha256', secret).update(rawBody).digest('hex')
  return crypto.timingSafeEqual(Buffer.from(expected), Buffer.from(signatureHeader || ''))
}</code></pre>
          <pre class="dev-code"><code>// Go 验签示例
mac := hmac.New(sha256.New, []byte(secret))
mac.Write(rawBody)
expected := "sha256=" + hex.EncodeToString(mac.Sum(nil))
valid := hmac.Equal([]byte(expected), []byte(r.Header.Get("X-BaldSquad-Signature")))</code></pre>

          <h3 class="dev-endpoint-title">重试策略</h3>
          <ul class="dev-list small">
            <li>仅 <code>2xx</code> 视为送达成功；失败后自动按指数退避重试，最多尝试 <strong>{{ webhookRetry.max_attempts }}</strong> 次（含首次投递）。</li>
            <li>初始退避 <strong>{{ webhookRetry.retry_base_seconds }}</strong> 秒，每次失败翻倍，上限 <strong>{{ webhookRetry.retry_max_seconds }}</strong> 秒；单次投递超时 <strong>{{ webhookRetry.timeout_seconds }}</strong> 秒。</li>
            <li>每次投递（含重试）都会记录事件、尝试次数、响应状态、耗时与错误信息，可在后台
              <NuxtLink to="/admin/webhooks">Webhooks → 投递日志</NuxtLink> 中筛选查看并手动重试。</li>
            <li>「发送测试」为同步测试请求，不进入自动重试队列。</li>
          </ul>
        </div>
      </section>
    </template>
  </div>
</template>

<style scoped>
.dev-page {
  max-width: 1080px;
}

.dev-hero {
  margin-bottom: 20px;
}

.dev-hero h1 {
  margin: 0 0 8px;
  font-size: 28px;
}

.dev-hero p {
  margin: 0 0 12px;
  max-width: 760px;
}

.dev-hero-actions {
  display: flex;
  gap: 10px;
  flex-wrap: wrap;
}

.dev-card {
  margin-bottom: 20px;
}

.dev-card code {
  font-size: 12px;
  background: #f1f5f9;
  border-radius: 4px;
  padding: 1px 5px;
}

.dev-code {
  background: #0f172a;
  color: #e2e8f0;
  border-radius: 8px;
  padding: 14px 16px;
  overflow-x: auto;
  font-size: 12.5px;
  line-height: 1.7;
  margin: 10px 0 16px;
}

.dev-code code {
  background: transparent;
  color: inherit;
  padding: 0;
  font-size: inherit;
}

.dev-list {
  margin: 8px 0 0;
  padding-left: 20px;
  line-height: 1.9;
}

.dev-table-wrap {
  overflow-x: auto;
}

.dev-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 13px;
}

.dev-table th,
.dev-table td {
  text-align: left;
  padding: 8px 10px;
  border-bottom: 1px solid #e2e8f0;
  vertical-align: top;
}

.dev-table th {
  background: #f8fafc;
  color: var(--text-muted);
  font-weight: 600;
  white-space: nowrap;
}

.dev-endpoint-group {
  margin-bottom: 18px;
}

.dev-endpoint-group:last-child {
  margin-bottom: 0;
}

.dev-endpoint-title {
  font-size: 15px;
  margin: 14px 0 8px;
}

.dev-method {
  display: inline-block;
  font-size: 11px;
  font-weight: 700;
  border-radius: 4px;
  padding: 1px 6px;
  margin-right: 6px;
  white-space: nowrap;
}

.dev-method-get {
  background: #dcfce7;
  color: #166534;
}

.dev-method-post {
  background: #dbeafe;
  color: #1d4ed8;
}

.dev-method-write {
  background: #fef3c7;
  color: #92400e;
}

.dev-path {
  word-break: break-all;
}
</style>
