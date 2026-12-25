<script setup lang="ts">
const { api } = useApi()
const { pick, locale } = useLocale()

const { data: docs, error } = await useAsyncData('developer-docs', () => api<any>('/docs'))

const scopeDescEn: Record<string, string> = {
  read: 'Read public content and personal data (GET / HEAD requests)',
  'learning:write': 'Write learning activity: progress, favorites, notes, quiz submission, notifications and avatar',
  'comment:write': 'Post and delete comments',
  'run:write': 'Run code online (POST /api/run)',
  manage: 'Access admin APIs (/api/admin/**); still limited by your account role'
}
const eventDescEn: Record<string, string> = {
  'user.registered': 'A new user signed up',
  'comment.created': 'A comment was posted (including replies)',
  'comment.replied': 'Someone replied to another comment',
  'chapter.published': 'A chapter was published (review approved or published directly by an admin)',
  'chapter.completed': 'A user completed a chapter',
  'course.completed': 'A user completed every published chapter of a course',
  'quiz.submitted': 'A signed-in user submitted a quiz'
}

const scopes = computed<any[]>(() =>
  (docs.value?.scopes || []).map((s: any) => ({
    ...s,
    description: locale.value === 'en' ? scopeDescEn[s.id] || s.description : s.description
  }))
)
const webhookEvents = computed<any[]>(() =>
  (docs.value?.webhook_events || []).map((e: any) => ({
    ...e,
    description: locale.value === 'en' ? eventDescEn[e.event] || e.description : e.description
  }))
)
const webhookRetry = computed<any>(() => docs.value?.webhook_retry || { max_attempts: 5, retry_base_seconds: 30, retry_max_seconds: 1800, timeout_seconds: 5 })

interface EndpointRow {
  method: string
  path: string
  scope: string
  note: string
}

const endpointGroups = computed<Array<{ title: string; rows: EndpointRow[] }>>(() => [
  {
    title: pick('公共接口（无需令牌也可访问）', 'Public endpoints (no token required)'),
    rows: [
      { method: 'GET', path: '/api/health', scope: pick('公开', 'Public'), note: pick('服务与数据库健康检查', 'Service and database health check') },
      { method: 'GET', path: '/api/docs', scope: pick('公开', 'Public'), note: pick('权限范围与 Webhook 事件元数据（本页数据来源）', 'Scope and webhook event metadata (data source for this page)') },
      { method: 'GET', path: '/api/home', scope: 'read', note: pick('首页推荐内容', 'Home page featured content') },
      { method: 'GET', path: '/api/categories', scope: 'read', note: pick('分类列表', 'Category list') },
      { method: 'GET', path: '/api/courses', scope: 'read', note: pick('课程列表，支持分类 / 难度 / 关键字筛选', 'Course list with category / level / keyword filters') },
      { method: 'GET', path: '/api/courses/:slug', scope: 'read', note: pick('课程详情与章节目录', 'Course details and chapter list') },
      { method: 'GET', path: '/api/courses/:slug/chapters/:chapterSlug', scope: 'read', note: pick('章节正文与随堂练习', 'Chapter content and quiz') },
      { method: 'GET', path: '/api/search', scope: 'read', note: pick('全文搜索（FTS5 / LIKE）', 'Full-text search (FTS5 / LIKE)') },
      { method: 'GET', path: '/api/paths', scope: 'read', note: pick('学习路径列表与详情（/paths/:slug）', 'Learning path list and details (/paths/:slug)') },
      { method: 'GET', path: '/api/site/config', scope: pick('公开', 'Public'), note: pick('站点名称、公告、主题等配置', 'Site name, announcement, theme and other settings') }
    ]
  },
  {
    title: pick('个人学习与社区', 'Personal learning & community'),
    rows: [
      { method: 'GET', path: '/api/auth/me', scope: 'read', note: pick('当前账号信息', 'Current account info') },
      { method: 'GET', path: '/api/me/learning', scope: 'read', note: pick('学习进度、收藏、笔记与统计', 'Progress, favorites, notes and stats') },
      { method: 'GET', path: '/api/me/notes', scope: 'read', note: pick('笔记列表，支持关键字搜索与导出（/export）', 'Note list with keyword search and export (/export)') },
      { method: 'GET', path: '/api/me/calendar', scope: 'read', note: pick('学习打卡日历与连续天数', 'Check-in calendar and streaks') },
      { method: 'GET', path: '/api/me/wrong-questions', scope: 'read', note: pick('错题本', 'Wrong-answer book') },
      { method: 'GET', path: '/api/me/notifications', scope: 'read', note: pick('站内消息通知', 'In-app notifications') },
      { method: 'POST', path: '/api/chapters/:id/progress', scope: 'learning:write', note: pick('标记章节完成 / 取消完成', 'Mark a chapter completed / uncompleted') },
      { method: 'POST', path: '/api/chapters/:id/note', scope: 'learning:write', note: pick('保存章节笔记', 'Save a chapter note') },
      { method: 'POST', path: '/api/courses/:id/favorite', scope: 'learning:write', note: pick('收藏 / 取消收藏课程', 'Bookmark / unbookmark a course') },
      { method: 'POST', path: '/api/quizzes/submit', scope: 'learning:write', note: pick('提交随堂测验答案', 'Submit quiz answers') },
      { method: 'POST', path: '/api/me/notifications/:id/read', scope: 'learning:write', note: pick('标记通知已读 / 全部已读', 'Mark notification read / read all') },
      { method: 'POST', path: '/api/chapters/:id/comments', scope: 'comment:write', note: pick('发表评论或回复（支持 @提及）', 'Post a comment or reply (supports @mentions)') },
      { method: 'DELETE', path: '/api/comments/:id', scope: 'comment:write', note: pick('删除自己的评论', 'Delete your own comment') },
      { method: 'POST', path: '/api/run', scope: 'run:write', note: pick('在线运行代码（受并发 / 超时限制）', 'Run code online (subject to concurrency / timeout limits)') },
      { method: 'GET/POST/DELETE', path: '/api/me/tokens', scope: pick('仅登录会话', 'Session only'), note: pick('访问令牌不能管理令牌、修改密码或退出登录', 'API tokens cannot manage tokens, change passwords or sign out') }
    ]
  },
  {
    title: pick('内容管理与后台（scope = manage，且受账号角色限制）', 'Content management & admin (scope = manage, still limited by role)'),
    rows: [
      { method: 'GET', path: '/api/admin/stats', scope: 'manage', note: pick('数据概览', 'Dashboard overview') },
      { method: 'GET/POST/PUT/DELETE', path: '/api/admin/courses', scope: 'manage', note: pick('课程管理（教师 / 助教仅能管理归属自己的课程）', 'Course management (teachers/assistants only manage their own courses)') },
      { method: 'GET/PUT/DELETE', path: '/api/admin/chapters/:id', scope: 'manage', note: pick('章节、题目与版本管理', 'Chapters, quizzes and version history') },
      { method: 'GET', path: '/api/admin/comments', scope: 'manage', note: pick('评论管理（隐藏 / 删除）', 'Comment moderation (hide / delete)') },
      { method: 'GET', path: '/api/admin/users', scope: 'manage', note: pick('用户管理（仅管理员）', 'User management (admins only)') },
      { method: 'GET', path: '/api/admin/runs', scope: 'manage', note: pick('代码运行记录与统计（/runs/stats）', 'Code run history and stats (/runs/stats)') },
      { method: 'GET', path: '/api/admin/analytics/overview', scope: 'manage', note: pick('运营报表与 CSV 导出（/analytics/export）', 'Analytics reports and CSV export (/analytics/export)') },
      { method: 'GET/POST/PUT/DELETE', path: '/api/admin/webhooks', scope: 'manage', note: pick('Webhook 管理；投递日志（/:id/deliveries）与手动重试（/:id/deliveries/:did/retry）', 'Webhook management; delivery logs (/:id/deliveries) and manual retry (/:id/deliveries/:did/retry)') }
    ]
  }
])

function methodClass(method: string) {
  if (method.startsWith('GET')) return 'dev-method dev-method-get'
  if (method.startsWith('POST')) return 'dev-method dev-method-post'
  if (method.startsWith('PUT') || method.startsWith('DELETE')) return 'dev-method dev-method-write'
  return 'dev-method'
}

useSeo({
  title: () => `${pick('开发者文档', 'Developer Docs')} - BaldSquad ${pick('开放 API 与 Webhooks', 'Open API & Webhooks')}`,
  description: () => pick(
    'BaldSquad 开放 API 文档：个人访问令牌与权限范围、接口列表、curl / JavaScript / Python 调用示例，以及 Webhook 事件、签名验签与重试策略。',
    'BaldSquad Open API docs: personal access tokens and scopes, endpoint reference, curl / JavaScript / Python examples, plus webhook events, signatures and retry policy.'
  ),
  path: '/developers'
})
</script>

<template>
  <div class="container section dev-page">
    <header class="dev-hero">
      <h1>{{ pick('开发者文档', 'Developer Docs') }}</h1>
      <p class="muted">
        {{ pick('使用个人访问令牌调用 BaldSquad 开放 API，或通过 Webhook 订阅平台事件。所有接口以 /api 为前缀，响应均为 JSON。', 'Call the BaldSquad Open API with personal access tokens, or subscribe to platform events via Webhooks. All endpoints are prefixed with /api and return JSON.') }}
      </p>
      <div class="dev-hero-actions">
        <NuxtLink to="/me" class="btn btn-primary btn-sm">{{ pick('创建访问令牌', 'Create access token') }}</NuxtLink>
        <NuxtLink to="/admin/webhooks" class="btn btn-outline btn-sm">{{ pick('管理 Webhooks', 'Manage Webhooks') }}</NuxtLink>
      </div>
    </header>

    <StateBlock v-if="error" type="error" :title="pick('文档数据加载失败', 'Failed to load docs data')" :description="pick('请稍后刷新页面重试', 'Please refresh the page and try again later')">
      <template #action>
        <button class="btn btn-outline" @click="refreshNuxtData('developer-docs')">{{ pick('重新加载', 'Reload') }}</button>
      </template>
    </StateBlock>

    <template v-else>
      <section id="auth" class="panel dev-card">
        <div class="panel-head">
          <span>🔐 {{ pick('认证方式', 'Authentication') }}</span>
        </div>
        <div class="panel-body">
          <p class="small">
            {{ pick('网页端使用登录后的 JWT。脚本、CI 或第三方工具请使用个人访问令牌（以 bs_ 开头，在', 'The web UI uses a JWT after sign-in. Scripts, CI and third-party tools should use a personal access token (starting with bs_, created in') }}
            <NuxtLink to="/me">{{ pick('学习中心 → 开放 API', 'My Learning → Open API') }}</NuxtLink>
            {{ pick('创建，明文仅展示一次）：', ' — shown in plaintext only once):') }}
          </p>
          <pre class="dev-code"><code># Bearer
curl -H "Authorization: Bearer bs_xxxxxxxx" http://localhost:18080/api/me/learning

# X-API-Key
curl -H "X-API-Key: bs_xxxxxxxx" http://localhost:18080/api/me/learning</code></pre>
          <ul class="dev-list small">
            <li>{{ pick('令牌权限 = 账号角色权限 ∩ 令牌所选 scope，遵循最小权限原则。', 'Token permissions = account role permissions ∩ selected scopes, following least privilege.') }}</li>
            <li>{{ pick('每个账号最多 10 个令牌，可随时撤销，撤销后立即失效。', 'Up to 10 tokens per account; revoke anytime — revoked tokens stop working immediately.') }}</li>
            <li>{{ pick('访问令牌不能用于修改密码、退出登录或管理访问令牌本身，这些操作只能使用网页登录会话。', 'API tokens cannot change passwords, sign out or manage tokens themselves — use a web session for those.') }}</li>
            <li>{{ pick('请勿在浏览器前端代码或公开仓库中暴露令牌。', 'Never expose tokens in front-end code or public repositories.') }}</li>
          </ul>
        </div>
      </section>

      <section id="scopes" class="panel dev-card">
        <div class="panel-head">
          <span>🎯 {{ pick('权限范围（Scopes）', 'Scopes') }}</span>
          <span class="muted small">{{ pick('创建令牌时未指定则默认 read', 'Defaults to read when omitted') }}</span>
        </div>
        <div class="panel-body">
          <div class="dev-table-wrap">
            <table class="dev-table">
              <thead>
                <tr>
                  <th>Scope</th>
                  <th>{{ pick('说明', 'Description') }}</th>
                  <th>{{ pick('默认', 'Default') }}</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="scope in scopes" :key="scope.id">
                  <td><code>{{ scope.id }}</code></td>
                  <td>{{ scope.description }}</td>
                  <td>{{ scope.default ? pick('是', 'Yes') : pick('否', 'No') }}</td>
                </tr>
              </tbody>
            </table>
          </div>
          <p class="muted small" style="margin-top: 8px">
            {{ pick('缺少所需 scope 的令牌请求会返回 403，错误信息会提示缺少的权限名称（例如 访问令牌缺少权限：learning:write）。历史创建的令牌（未记录 scope）保持通配权限。', 'Requests missing a required scope return 403 with the missing scope name in the error (e.g. 访问令牌缺少权限：learning:write). Legacy tokens created before scopes existed keep full access.') }}
          </p>
        </div>
      </section>

      <section id="endpoints" class="panel dev-card">
        <div class="panel-head">
          <span>📚 {{ pick('接口参考', 'API Reference') }}</span>
        </div>
        <div class="panel-body">
          <div v-for="group in endpointGroups" :key="group.title" class="dev-endpoint-group">
            <h3 class="dev-endpoint-title">{{ group.title }}</h3>
            <div class="dev-table-wrap">
              <table class="dev-table">
                <thead>
                  <tr>
                    <th style="width: 150px">{{ pick('方法与路径', 'Method & path') }}</th>
                    <th style="width: 130px">{{ pick('所需 Scope', 'Required scope') }}</th>
                    <th>{{ pick('说明', 'Description') }}</th>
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
          <span>🧪 {{ pick('调用示例', 'Examples') }}</span>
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

          <h3 class="dev-endpoint-title">{{ pick('发布评论（需要 comment:write）', 'Post a comment (requires comment:write)') }}</h3>
          <pre class="dev-code"><code>curl -X POST http://localhost:18080/api/chapters/12/comments \
  -H "Authorization: Bearer bs_xxxxxxxx" \
  -H "Content-Type: application/json" \
  -d '{"content":"Hello from the Open API"}'</code></pre>
        </div>
      </section>

      <section id="webhooks" class="panel dev-card">
        <div class="panel-head">
          <span>🔔 Webhooks</span>
          <span class="muted small">{{ pick('管理员在后台「Webhooks」配置回调地址与订阅事件', 'Admins configure callback URLs and events in Admin → Webhooks') }}</span>
        </div>
        <div class="panel-body">
          <h3 class="dev-endpoint-title">{{ pick('支持的事件', 'Supported events') }}</h3>
          <div class="dev-table-wrap">
            <table class="dev-table">
              <thead>
                <tr>
                  <th style="width: 200px">{{ pick('事件', 'Event') }}</th>
                  <th>{{ pick('触发时机', 'When it fires') }}</th>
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

          <h3 class="dev-endpoint-title">{{ pick('请求格式与验签', 'Payload & signature verification') }}</h3>
          <p class="small">
            {{ pick('事件发生时平台会向你的回调地址发送 POST JSON 请求，请求体结构为 { "event": "...", "timestamp": "...", "data": { ... } }，并携带以下请求头：', 'When an event fires, the platform sends a POST JSON request to your callback URL with the body { "event": "...", "timestamp": "...", "data": { ... } } and these headers:') }}
          </p>
          <ul class="dev-list small">
            <li><code>X-BaldSquad-Event</code> — {{ pick('事件名称，例如 chapter.published', 'event name, e.g. chapter.published') }}</li>
            <li><code>X-BaldSquad-Signature</code> — <code>sha256=HMAC-SHA256(secret, {{ pick('原始请求体', 'raw request body') }})</code>, {{ pick('secret 即后台配置的签名密钥', 'where secret is the signing secret configured in admin') }}</li>
            <li><code>User-Agent</code>: <code>BaldSquad-Webhook/1.0</code></li>
          </ul>
          <pre class="dev-code"><code>// Node.js
import crypto from 'node:crypto'

function verify(rawBody, signatureHeader, secret) {
  const expected = 'sha256=' + crypto.createHmac('sha256', secret).update(rawBody).digest('hex')
  return crypto.timingSafeEqual(Buffer.from(expected), Buffer.from(signatureHeader || ''))
}</code></pre>
          <pre class="dev-code"><code>// Go
mac := hmac.New(sha256.New, []byte(secret))
mac.Write(rawBody)
expected := "sha256=" + hex.EncodeToString(mac.Sum(nil))
valid := hmac.Equal([]byte(expected), []byte(r.Header.Get("X-BaldSquad-Signature")))</code></pre>

          <h3 class="dev-endpoint-title">{{ pick('重试策略', 'Retry policy') }}</h3>
          <ul class="dev-list small">
            <li>{{ pick(`仅 2xx 视为送达成功；失败后自动按指数退避重试，最多尝试 ${webhookRetry.max_attempts} 次（含首次投递）。`, `Only 2xx counts as delivered; failures are retried with exponential backoff, up to ${webhookRetry.max_attempts} attempts (including the first delivery).`) }}</li>
            <li>{{ pick(`初始退避 ${webhookRetry.retry_base_seconds} 秒，每次失败翻倍，上限 ${webhookRetry.retry_max_seconds} 秒；单次投递超时 ${webhookRetry.timeout_seconds} 秒。`, `Initial backoff ${webhookRetry.retry_base_seconds}s, doubling after each failure up to ${webhookRetry.retry_max_seconds}s; per-request timeout ${webhookRetry.timeout_seconds}s.`) }}</li>
            <li>
              {{ pick('每次投递（含重试）都会记录事件、尝试次数、响应状态、耗时与错误信息，可在后台', 'Every attempt records event, attempt count, response status, duration and error; review and retry manually in Admin →') }}
              <NuxtLink to="/admin/webhooks">Webhooks → {{ pick('投递日志', 'Delivery logs') }}</NuxtLink>.
            </li>
            <li>{{ pick('「发送测试」为同步测试请求，不进入自动重试队列。', '"Send test" is a synchronous test request and does not enter the automatic retry queue.') }}</li>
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
