<script setup lang="ts">
definePageMeta({
  middleware: 'auth'
})

const { api } = useApi()
const { user, changePassword } = useAuth()
const activeTab = ref<'progress' | 'favorites' | 'notes' | 'wrong' | 'tokens'>('progress')
const wrongOverride = ref<number | null>(null)

const avatarSaving = ref(false)
const avatarError = ref('')
const avatarSuccess = ref('')
const avatarPresets = ['🐱', '🐶', '🦊', '🐼', '🐯', '🐸', '🦉', '🚀']

async function setAvatar(avatar: string) {
  avatarError.value = ''
  avatarSuccess.value = ''
  avatarSaving.value = true
  try {
    const res = await api<any>('/me/avatar', { method: 'PUT', body: { avatar } })
    if (res?.user) user.value = res.user
    avatarSuccess.value = avatar ? '头像已更新' : '头像已移除'
  } catch (err) {
    avatarError.value = getErrorMessage(err, '更新头像失败')
  } finally {
    avatarSaving.value = false
  }
}

async function uploadAvatar(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) return
  avatarError.value = ''
  avatarSuccess.value = ''
  avatarSaving.value = true
  try {
    const form = new FormData()
    form.append('file', file)
    const res = await api<any>('/me/avatar/upload', { method: 'POST', body: form })
    if (res?.user) user.value = res.user
    avatarSuccess.value = '头像已更新'
  } catch (err) {
    avatarError.value = getErrorMessage(err, '上传头像失败')
  } finally {
    avatarSaving.value = false
    input.value = ''
  }
}

const passwordForm = reactive({ oldPassword: '', newPassword: '', confirm: '' })
const passwordSaving = ref(false)
const passwordError = ref('')
const passwordSuccess = ref('')
const strength = computed(() => passwordStrength(passwordForm.newPassword))

async function submitPassword() {
  passwordError.value = ''
  passwordSuccess.value = ''
  if (!passwordForm.oldPassword || !passwordForm.newPassword) {
    passwordError.value = '请填写原密码和新密码'
    return
  }
  if (passwordForm.newPassword.length < 6) {
    passwordError.value = '新密码至少需要 6 个字符'
    return
  }
  if (passwordForm.newPassword === passwordForm.oldPassword) {
    passwordError.value = '新密码不能与原密码相同'
    return
  }
  if (passwordForm.newPassword !== passwordForm.confirm) {
    passwordError.value = '两次输入的新密码不一致'
    return
  }
  passwordSaving.value = true
  try {
    await changePassword(passwordForm.oldPassword, passwordForm.newPassword)
    passwordForm.oldPassword = ''
    passwordForm.newPassword = ''
    passwordForm.confirm = ''
    passwordSuccess.value = '密码修改成功，其他设备上的登录已失效'
  } catch (err) {
    passwordError.value = getErrorMessage(err, '修改密码失败')
  } finally {
    passwordSaving.value = false
  }
}

const { data, pending } = await useAsyncData(
  () => `learning-${user.value?.id || 0}`,
  () => api<any>('/me/learning')
)

const wrongCount = computed(() => wrongOverride.value ?? data.value?.stats?.wrong_count ?? 0)

const tokens = ref<any[]>([])
const tokensLoaded = ref(false)
const tokenName = ref('')
const tokenScopes = ref<string[]>(['read'])
const scopeCatalog = ref<Array<{ id: string; description: string }>>([])
const creatingToken = ref(false)
const newToken = ref('')
const tokenError = ref('')
const tokenSuccess = ref('')

async function loadScopeCatalog() {
  if (scopeCatalog.value.length) return
  try {
    const docs = await api<any>('/docs')
    scopeCatalog.value = docs.scopes || []
  } catch {
    // 文档接口不可用时至少保留默认只读权限，避免阻塞令牌管理
    scopeCatalog.value = [{ id: 'read', description: '读取公开内容与个人数据（GET / HEAD 请求）' }]
  }
}

function selectAllScopes() {
  tokenScopes.value = scopeCatalog.value.map((scope) => scope.id)
}

function selectReadScope() {
  tokenScopes.value = ['read']
}

async function loadTokens() {
  try {
    await loadScopeCatalog()
    const res = await api<any>('/me/tokens')
    tokens.value = res.items || []
    tokensLoaded.value = true
  } catch (err) {
    tokenError.value = getErrorMessage(err, '加载访问令牌失败')
  }
}

async function createToken() {
  tokenError.value = ''
  tokenSuccess.value = ''
  const name = tokenName.value.trim()
  if (!name) {
    tokenError.value = '请填写令牌名称'
    return
  }
  if (!tokenScopes.value.length) {
    tokenError.value = '请至少选择一个权限范围'
    return
  }
  creatingToken.value = true
  try {
    const res = await api<any>('/me/tokens', { method: 'POST', body: { name, scopes: tokenScopes.value } })
    newToken.value = res.token
    tokenName.value = ''
    tokenScopes.value = ['read']
    tokenSuccess.value = '令牌已创建，请立即保存，仅显示这一次'
    await loadTokens()
  } catch (err) {
    tokenError.value = getErrorMessage(err, '创建令牌失败')
  } finally {
    creatingToken.value = false
  }
}

async function deleteToken(item: any) {
  if (!window.confirm(`确定撤销令牌「${item.name}」吗？撤销后使用该令牌的请求将立即失效。`)) return
  try {
    await api(`/me/tokens/${item.id}`, { method: 'DELETE' })
    tokenSuccess.value = '令牌已撤销'
    await loadTokens()
  } catch (err) {
    tokenError.value = getErrorMessage(err, '删除令牌失败')
  }
}

async function copyNewToken() {
  try {
    await navigator.clipboard.writeText(newToken.value)
    tokenSuccess.value = '已复制到剪贴板'
  } catch {
    tokenError.value = '复制失败，请手动选择复制'
  }
}

function formatTokenTime(value: string) {
  if (!value) return '从未使用'
  const d = new Date(value)
  if (Number.isNaN(d.getTime())) return value
  return d.toLocaleString('zh-CN', { hour12: false })
}

watch(activeTab, (tab) => {
  if (tab === 'tokens' && !tokensLoaded.value) loadTokens()
})

const tabs = computed(() => [
  { key: 'progress' as const, label: '学习进度', count: data.value?.progress?.length || 0 },
  { key: 'favorites' as const, label: '我的收藏', count: data.value?.favorites?.length || 0 },
  { key: 'notes' as const, label: '我的笔记', count: data.value?.notes?.length || 0 },
  { key: 'wrong' as const, label: '错题本', count: wrongCount.value },
  { key: 'tokens' as const, label: '开放 API', count: tokens.value.length }
])

useHead({
  title: '学习中心 - BaldSquad',
  meta: [{ name: 'robots', content: 'noindex, nofollow' }]
})
</script>

<template>
  <div>
    <div class="page-head">
      <div class="container">
        <h1 class="page-title">学习中心</h1>
        <p class="page-desc">{{ user?.username }}，继续坚持，每天进步一点点</p>
      </div>
    </div>

    <div class="container section">
      <div class="panel profile-panel">
        <div class="panel-body profile-body">
          <div class="profile-avatar">
            <UserAvatar :user="user" size="lg" />
            <div>
              <div class="profile-name">{{ user?.username }}</div>
              <div class="muted small">选择表情或上传图片作为头像，会显示在评论与导航中</div>
            </div>
          </div>
          <div class="profile-avatar-actions">
            <div class="avatar-presets">
              <button
                v-for="emoji in avatarPresets"
                :key="emoji"
                type="button"
                class="avatar-preset"
                :class="{ active: user?.avatar === emoji }"
                :disabled="avatarSaving"
                @click="setAvatar(emoji)"
              >
                {{ emoji }}
              </button>
            </div>
            <div class="avatar-buttons">
              <label class="btn btn-outline btn-sm avatar-upload-btn">
                {{ avatarSaving ? '处理中…' : '上传头像图片' }}
                <input type="file" accept="image/png,image/jpeg,image/gif,image/webp" hidden @change="uploadAvatar" />
              </label>
              <button v-if="user?.avatar" type="button" class="btn btn-ghost btn-sm" :disabled="avatarSaving" @click="setAvatar('')">
                移除头像
              </button>
            </div>
            <div v-if="avatarError" class="form-error">{{ avatarError }}</div>
            <div v-else-if="avatarSuccess" class="small" style="color: var(--success)">{{ avatarSuccess }}</div>
          </div>
        </div>
      </div>

      <div class="stat-grid mb-4" style="margin-bottom: 24px">
        <div class="stat-card">
          <div class="value">{{ data?.stats?.completed || 0 }}</div>
          <div class="label">已完成章节</div>
        </div>
        <div class="stat-card">
          <div class="value">{{ data?.stats?.favorites || 0 }}</div>
          <div class="label">收藏课程</div>
        </div>
        <div class="stat-card">
          <div class="value">{{ data?.stats?.notes || 0 }}</div>
          <div class="label">学习笔记</div>
        </div>
        <div class="stat-card">
          <div class="value">{{ data?.stats?.quiz_correct || 0 }} / {{ data?.stats?.quiz_total || 0 }}</div>
          <div class="label">测验答对 / 总题数</div>
        </div>
      </div>

      <CheckinCalendar />

      <div class="filter-bar" style="margin-top: 24px">
        <button
          v-for="tab in tabs"
          :key="tab.key"
          class="filter-chip"
          :class="{ active: activeTab === tab.key }"
          @click="activeTab = tab.key"
        >
          {{ tab.label }}（{{ tab.count }}）
        </button>
      </div>

      <StateBlock v-if="pending" type="loading" title="正在加载学习数据…" />

      <template v-else>
        <div v-if="activeTab === 'progress' || activeTab === 'favorites'" class="panel" style="margin-top: 0">
        <template v-if="activeTab === 'progress'">
          <div class="panel-head">
            <span>📖 学习进度</span>
            <span class="muted small">最近完成的章节</span>
          </div>
          <div v-if="data?.progress?.length" class="chapter-list" style="border: none; box-shadow: none">
            <NuxtLink
              v-for="item in data.progress"
              :key="item.chapter_id"
              :to="`/learn/${item.course_slug}/${item.chapter_slug}`"
              class="chapter-row"
            >
              <span class="chapter-index">✓</span>
              <div class="chapter-row-main">
                <div class="chapter-row-title">{{ item.chapter_title }}</div>
                <div class="chapter-row-summary">{{ item.course_title }}</div>
              </div>
              <span class="muted small">继续学习 →</span>
            </NuxtLink>
          </div>
          <StateBlock v-else type="empty" icon="🚀" title="还没有学习记录">
            <NuxtLink to="/courses" style="color: var(--primary)">去挑选一门课程 →</NuxtLink>
          </StateBlock>
        </template>

        <template v-else-if="activeTab === 'favorites'">
          <div class="panel-head">
            <span>⭐ 我的收藏</span>
            <span class="muted small">共 {{ data?.favorites?.length || 0 }} 门</span>
          </div>
          <div class="panel-body">
            <div v-if="data?.favorites?.length" class="course-grid">
              <CourseCard v-for="course in data.favorites" :key="course.id" :course="course" />
            </div>
            <StateBlock v-else type="empty" icon="☆" title="还没有收藏课程" description="在课程详情页点击收藏，方便下次继续学习" />
          </div>
        </template>

        </div>
        <NotesManager v-else-if="activeTab === 'notes'" />
        <WrongBook v-else-if="activeTab === 'wrong'" @update:count="wrongOverride = $event" />
        <div v-else-if="activeTab === 'tokens'" class="panel" style="margin-top: 0">
          <div class="panel-head">
            <span>🔑 个人访问令牌（开放 API）</span>
            <span class="muted small">
              使用 Authorization: Bearer &lt;token&gt; 或 X-API-Key 调用 API ·
              <NuxtLink to="/developers">开发者文档 →</NuxtLink>
            </span>
          </div>
          <div class="panel-body">
            <div class="token-create-row">
              <input
                v-model="tokenName"
                class="form-input"
                placeholder="令牌名称，例如：CI 脚本 / 个人自动化"
                maxlength="40"
                @keyup.enter="createToken"
              />
              <button class="btn btn-primary" :disabled="creatingToken" @click="createToken">
                {{ creatingToken ? '创建中…' : '创建令牌' }}
              </button>
            </div>
            <div class="token-scopes">
              <div class="token-scopes-head">
                <span class="muted small">权限范围（令牌只能调用所选范围内的接口）：</span>
                <button type="button" class="btn btn-ghost btn-sm" @click="selectAllScopes">全选</button>
                <button type="button" class="btn btn-ghost btn-sm" @click="selectReadScope">仅只读</button>
              </div>
              <label v-for="scope in scopeCatalog" :key="scope.id" class="token-scope-option">
                <input v-model="tokenScopes" type="checkbox" :value="scope.id" />
                <code>{{ scope.id }}</code>
                <span class="muted small">{{ scope.description }}</span>
              </label>
            </div>
            <p v-if="tokenError" class="form-error">{{ tokenError }}</p>
            <p v-else-if="tokenSuccess" class="small" style="color: var(--success)">{{ tokenSuccess }}</p>
            <div v-if="newToken" class="token-new">
              <div class="muted small">请立即保存以下令牌（只显示一次）：</div>
              <div class="token-value">
                <code>{{ newToken }}</code>
                <button class="btn btn-outline btn-sm" @click="copyNewToken">复制</button>
              </div>
            </div>
            <div v-if="tokens.length" class="token-list">
              <div v-for="item in tokens" :key="item.id" class="token-item">
                <div>
                  <div style="font-weight: 600">{{ item.name }}</div>
                  <div class="muted small">
                    前缀 <code>{{ item.prefix }}…</code> · 创建于 {{ formatTokenTime(item.created_at) }} · 最近使用：{{ formatTokenTime(item.last_used_at) }}
                  </div>
                  <div v-if="item.scopes?.length" class="token-scope-tags">
                    <code v-for="scope in item.scopes" :key="scope" class="token-scope-tag">{{ scope }}</code>
                  </div>
                </div>
                <button class="btn btn-ghost btn-sm" @click="deleteToken(item)">撤销</button>
              </div>
            </div>
            <StateBlock
              v-else
              type="empty"
              compact
              icon="🔑"
              title="还没有访问令牌"
              description="创建令牌后可用于脚本、CI 或第三方工具调用 BaldSquad API"
            />
          </div>
        </div>
      </template>

      <div class="panel">
        <div class="panel-head">
          <span>🔒 账号安全</span>
          <span class="muted small">修改登录密码</span>
        </div>
        <div class="panel-body">
          <div
            v-if="user?.must_change_password"
            class="form-error"
            style="background: #fef2f2; padding: 10px 12px; border-radius: 8px; margin-bottom: 16px"
          >
            当前账号仍在使用初始密码，请立即修改密码以确保账号安全。
          </div>
          <form style="max-width: 420px" @submit.prevent="submitPassword">
            <div class="form-field">
              <label class="form-label" for="old-password">原密码</label>
              <input id="old-password" v-model="passwordForm.oldPassword" class="form-input" type="password" autocomplete="current-password" />
            </div>
            <div class="form-field">
              <label class="form-label" for="new-password">新密码</label>
              <input id="new-password" v-model="passwordForm.newPassword" class="form-input" type="password" placeholder="至少 6 个字符" autocomplete="new-password" />
              <div v-if="passwordForm.newPassword" class="password-meter">
                <div class="password-meter-bar">
                  <span :style="{ width: `${Math.max(strength.score, 1) * 25}%`, background: strength.color }"></span>
                </div>
                <span class="password-meter-label" :style="{ color: strength.color }">
                  {{ strength.label }} · {{ strength.hint }}
                </span>
              </div>
            </div>
            <div class="form-field">
              <label class="form-label" for="confirm-password">确认新密码</label>
              <input id="confirm-password" v-model="passwordForm.confirm" class="form-input" type="password" autocomplete="new-password" />
            </div>
            <p v-if="passwordError" class="form-error">{{ passwordError }}</p>
            <p v-else-if="passwordSuccess" class="small" style="color: var(--success)">{{ passwordSuccess }}</p>
            <button type="submit" class="btn btn-primary" :disabled="passwordSaving">
              {{ passwordSaving ? '保存中…' : '修改密码' }}
            </button>
          </form>
        </div>
      </div>
    </div>
  </div>
</template>
