<script setup lang="ts">
definePageMeta({
  middleware: 'auth'
})

const { api } = useApi()
const { user, changePassword } = useAuth()
const { pick, locale } = useLocale()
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
    avatarSuccess.value = avatar ? pick('头像已更新', 'Avatar updated') : pick('头像已移除', 'Avatar removed')
  } catch (err) {
    avatarError.value = getErrorMessage(err, pick('更新头像失败', 'Failed to update avatar'))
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
    avatarSuccess.value = pick('头像已更新', 'Avatar updated')
  } catch (err) {
    avatarError.value = getErrorMessage(err, pick('上传头像失败', 'Failed to upload avatar'))
  } finally {
    avatarSaving.value = false
    input.value = ''
  }
}

const passwordForm = reactive({ oldPassword: '', newPassword: '', confirm: '' })
const passwordSaving = ref(false)
const passwordError = ref('')
const passwordSuccess = ref('')
const strength = computed(() => passwordStrength(passwordForm.newPassword, locale.value))

async function submitPassword() {
  passwordError.value = ''
  passwordSuccess.value = ''
  if (!passwordForm.oldPassword || !passwordForm.newPassword) {
    passwordError.value = pick('请填写原密码和新密码', 'Please enter your current and new password')
    return
  }
  if (passwordForm.newPassword.length < 6) {
    passwordError.value = pick('新密码至少需要 6 个字符', 'New password must be at least 6 characters')
    return
  }
  if (passwordForm.newPassword === passwordForm.oldPassword) {
    passwordError.value = pick('新密码不能与原密码相同', 'New password must be different from the current one')
    return
  }
  if (passwordForm.newPassword !== passwordForm.confirm) {
    passwordError.value = pick('两次输入的新密码不一致', 'The new passwords do not match')
    return
  }
  passwordSaving.value = true
  try {
    await changePassword(passwordForm.oldPassword, passwordForm.newPassword)
    passwordForm.oldPassword = ''
    passwordForm.newPassword = ''
    passwordForm.confirm = ''
    passwordSuccess.value = pick('密码修改成功，其他设备上的登录已失效', 'Password changed; sessions on other devices have been signed out')
  } catch (err) {
    passwordError.value = getErrorMessage(err, pick('修改密码失败', 'Failed to change password'))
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

const scopeDescriptionEn: Record<string, string> = {
  read: 'Read public content and personal data (GET / HEAD requests)',
  'learning:write': 'Write learning activity: progress, favorites, notes, quiz submission, notifications and avatar',
  'comment:write': 'Post and delete comments',
  'run:write': 'Run code online (POST /api/run)',
  manage: 'Access admin APIs (/api/admin/**); still limited by your account role'
}

function scopeDescription(scope: { id: string; description: string }) {
  if (locale.value !== 'en') return scope.description
  return scopeDescriptionEn[scope.id] || scope.description
}

async function loadTokens() {
  try {
    await loadScopeCatalog()
    const res = await api<any>('/me/tokens')
    tokens.value = res.items || []
    tokensLoaded.value = true
  } catch (err) {
    tokenError.value = getErrorMessage(err, pick('加载访问令牌失败', 'Failed to load access tokens'))
  }
}

async function createToken() {
  tokenError.value = ''
  tokenSuccess.value = ''
  const name = tokenName.value.trim()
  if (!name) {
    tokenError.value = pick('请填写令牌名称', 'Please enter a token name')
    return
  }
  if (!tokenScopes.value.length) {
    tokenError.value = pick('请至少选择一个权限范围', 'Please select at least one scope')
    return
  }
  creatingToken.value = true
  try {
    const res = await api<any>('/me/tokens', { method: 'POST', body: { name, scopes: tokenScopes.value } })
    newToken.value = res.token
    tokenName.value = ''
    tokenScopes.value = ['read']
    tokenSuccess.value = pick('令牌已创建，请立即保存，仅显示这一次', 'Token created — copy it now, it will only be shown once')
    await loadTokens()
  } catch (err) {
    tokenError.value = getErrorMessage(err, pick('创建令牌失败', 'Failed to create token'))
  } finally {
    creatingToken.value = false
  }
}

async function deleteToken(item: any) {
  const message = pick(
    `确定撤销令牌「${item.name}」吗？撤销后使用该令牌的请求将立即失效。`,
    `Revoke token "${item.name}"? Requests using it will fail immediately.`
  )
  if (!window.confirm(message)) return
  try {
    await api(`/me/tokens/${item.id}`, { method: 'DELETE' })
    tokenSuccess.value = pick('令牌已撤销', 'Token revoked')
    await loadTokens()
  } catch (err) {
    tokenError.value = getErrorMessage(err, pick('删除令牌失败', 'Failed to delete token'))
  }
}

async function copyNewToken() {
  try {
    await navigator.clipboard.writeText(newToken.value)
    tokenSuccess.value = pick('已复制到剪贴板', 'Copied to clipboard')
  } catch {
    tokenError.value = pick('复制失败，请手动选择复制', 'Copy failed, please select and copy manually')
  }
}

function formatTokenTime(value: string) {
  if (!value) return pick('从未使用', 'Never used')
  const d = new Date(value)
  if (Number.isNaN(d.getTime())) return value
  return d.toLocaleString(locale.value === 'en' ? 'en-US' : 'zh-CN', { hour12: false })
}

watch(activeTab, (tab) => {
  if (tab === 'tokens' && !tokensLoaded.value) loadTokens()
})

const tabs = computed(() => [
  { key: 'progress' as const, label: pick('学习进度', 'Progress'), count: data.value?.progress?.length || 0 },
  { key: 'favorites' as const, label: pick('我的收藏', 'Favorites'), count: data.value?.favorites?.length || 0 },
  { key: 'notes' as const, label: pick('我的笔记', 'Notes'), count: data.value?.notes?.length || 0 },
  { key: 'wrong' as const, label: pick('错题本', 'Wrong Answers'), count: wrongCount.value },
  { key: 'tokens' as const, label: pick('开放 API', 'Open API'), count: tokens.value.length }
])

useHead({
  title: () => `${pick('学习中心', 'My Learning')} - BaldSquad`,
  meta: [{ name: 'robots', content: 'noindex, nofollow' }]
})
</script>

<template>
  <div>
    <div class="page-head">
      <div class="container">
        <h1 class="page-title">{{ pick('学习中心', 'My Learning') }}</h1>
        <p class="page-desc">{{ user?.username }}{{ pick('，继续坚持，每天进步一点点', ', keep going — a little progress every day') }}</p>
      </div>
    </div>

    <div class="container section">
      <div class="panel profile-panel">
        <div class="panel-body profile-body">
          <div class="profile-avatar">
            <UserAvatar :user="user" size="lg" />
            <div>
              <div class="profile-name">{{ user?.username }}</div>
              <div class="muted small">{{ pick('选择表情或上传图片作为头像，会显示在评论与导航中', 'Pick an emoji or upload an image; it will show in comments and navigation') }}</div>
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
                {{ avatarSaving ? pick('处理中…', 'Processing…') : pick('上传头像图片', 'Upload avatar image') }}
                <input type="file" accept="image/png,image/jpeg,image/gif,image/webp" hidden @change="uploadAvatar" />
              </label>
              <button v-if="user?.avatar" type="button" class="btn btn-ghost btn-sm" :disabled="avatarSaving" @click="setAvatar('')">
                {{ pick('移除头像', 'Remove avatar') }}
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
          <div class="label">{{ pick('已完成章节', 'Completed lessons') }}</div>
        </div>
        <div class="stat-card">
          <div class="value">{{ data?.stats?.favorites || 0 }}</div>
          <div class="label">{{ pick('收藏课程', 'Saved courses') }}</div>
        </div>
        <div class="stat-card">
          <div class="value">{{ data?.stats?.notes || 0 }}</div>
          <div class="label">{{ pick('学习笔记', 'Notes') }}</div>
        </div>
        <div class="stat-card">
          <div class="value">{{ data?.stats?.quiz_correct || 0 }} / {{ data?.stats?.quiz_total || 0 }}</div>
          <div class="label">{{ pick('测验答对 / 总题数', 'Quiz correct / total') }}</div>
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

      <StateBlock v-if="pending" type="loading" :title="pick('正在加载学习数据…', 'Loading learning data…')" />

      <template v-else>
        <div v-if="activeTab === 'progress' || activeTab === 'favorites'" class="panel" style="margin-top: 0">
        <template v-if="activeTab === 'progress'">
          <div class="panel-head">
            <span>📖 {{ pick('学习进度', 'Progress') }}</span>
            <span class="muted small">{{ pick('最近完成的章节', 'Recently completed lessons') }}</span>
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
              <span class="muted small">{{ pick('继续学习 →', 'Continue →') }}</span>
            </NuxtLink>
          </div>
          <StateBlock v-else type="empty" icon="🚀" :title="pick('还没有学习记录', 'No learning history yet')">
            <NuxtLink to="/courses" style="color: var(--primary)">{{ pick('去挑选一门课程 →', 'Browse courses →') }}</NuxtLink>
          </StateBlock>
        </template>

        <template v-else-if="activeTab === 'favorites'">
          <div class="panel-head">
            <span>⭐ {{ pick('我的收藏', 'Favorites') }}</span>
            <span class="muted small">{{ pick(`共 ${data?.favorites?.length || 0} 门`, `${data?.favorites?.length || 0} courses`) }}</span>
          </div>
          <div class="panel-body">
            <div v-if="data?.favorites?.length" class="course-grid">
              <CourseCard v-for="course in data.favorites" :key="course.id" :course="course" />
            </div>
            <StateBlock v-else type="empty" icon="☆" :title="pick('还没有收藏课程', 'No saved courses yet')" :description="pick('在课程详情页点击收藏，方便下次继续学习', 'Bookmark courses on their detail page to continue later')" />
          </div>
        </template>

        </div>
        <NotesManager v-else-if="activeTab === 'notes'" />
        <WrongBook v-else-if="activeTab === 'wrong'" @update:count="wrongOverride = $event" />
        <div v-else-if="activeTab === 'tokens'" class="panel" style="margin-top: 0">
          <div class="panel-head">
            <span>🔑 {{ pick('个人访问令牌（开放 API）', 'Personal Access Tokens (Open API)') }}</span>
            <span class="muted small">
              {{ pick('使用 Authorization: Bearer <token> 或 X-API-Key 调用 API', 'Call the API with Authorization: Bearer <token> or X-API-Key') }} ·
              <NuxtLink to="/developers">{{ pick('开发者文档 →', 'Developer docs →') }}</NuxtLink>
            </span>
          </div>
          <div class="panel-body">
            <div class="token-create-row">
              <input
                v-model="tokenName"
                class="form-input"
                :placeholder="pick('令牌名称，例如：CI 脚本 / 个人自动化', 'Token name, e.g. CI script / personal automation')"
                maxlength="40"
                @keyup.enter="createToken"
              />
              <button class="btn btn-primary" :disabled="creatingToken" @click="createToken">
                {{ creatingToken ? pick('创建中…', 'Creating…') : pick('创建令牌', 'Create token') }}
              </button>
            </div>
            <div class="token-scopes">
              <div class="token-scopes-head">
                <span class="muted small">{{ pick('权限范围（令牌只能调用所选范围内的接口）：', 'Scopes (the token can only call APIs within the selected scopes):') }}</span>
                <button type="button" class="btn btn-ghost btn-sm" @click="selectAllScopes">{{ pick('全选', 'Select all') }}</button>
                <button type="button" class="btn btn-ghost btn-sm" @click="selectReadScope">{{ pick('仅只读', 'Read only') }}</button>
              </div>
              <label v-for="scope in scopeCatalog" :key="scope.id" class="token-scope-option">
                <input v-model="tokenScopes" type="checkbox" :value="scope.id" />
                <code>{{ scope.id }}</code>
                <span class="muted small">{{ scopeDescription(scope) }}</span>
              </label>
            </div>
            <p v-if="tokenError" class="form-error">{{ tokenError }}</p>
            <p v-else-if="tokenSuccess" class="small" style="color: var(--success)">{{ tokenSuccess }}</p>
            <div v-if="newToken" class="token-new">
              <div class="muted small">{{ pick('请立即保存以下令牌（只显示一次）：', 'Copy this token now (it is shown only once):') }}</div>
              <div class="token-value">
                <code>{{ newToken }}</code>
                <button class="btn btn-outline btn-sm" @click="copyNewToken">{{ pick('复制', 'Copy') }}</button>
              </div>
            </div>
            <div v-if="tokens.length" class="token-list">
              <div v-for="item in tokens" :key="item.id" class="token-item">
                <div>
                  <div style="font-weight: 600">{{ item.name }}</div>
                  <div class="muted small">
                    {{ pick('前缀', 'Prefix') }} <code>{{ item.prefix }}…</code> · {{ pick('创建于', 'Created') }} {{ formatTokenTime(item.created_at) }} · {{ pick('最近使用：', 'Last used:') }} {{ formatTokenTime(item.last_used_at) }}
                  </div>
                  <div v-if="item.scopes?.length" class="token-scope-tags">
                    <code v-for="scope in item.scopes" :key="scope" class="token-scope-tag">{{ scope }}</code>
                  </div>
                </div>
                <button class="btn btn-ghost btn-sm" @click="deleteToken(item)">{{ pick('撤销', 'Revoke') }}</button>
              </div>
            </div>
            <StateBlock
              v-else
              type="empty"
              compact
              icon="🔑"
              :title="pick('还没有访问令牌', 'No access tokens yet')"
              :description="pick('创建令牌后可用于脚本、CI 或第三方工具调用 BaldSquad API', 'Create a token for scripts, CI or third-party tools to call the BaldSquad API')"
            />
          </div>
        </div>
      </template>

      <div class="panel">
        <div class="panel-head">
          <span>🔒 {{ pick('账号安全', 'Account Security') }}</span>
          <span class="muted small">{{ pick('修改登录密码', 'Change your password') }}</span>
        </div>
        <div class="panel-body">
          <div
            v-if="user?.must_change_password"
            class="form-error"
            style="background: #fef2f2; padding: 10px 12px; border-radius: 8px; margin-bottom: 16px"
          >
            {{ pick('当前账号仍在使用初始密码，请立即修改密码以确保账号安全。', 'This account is still using its initial password. Please change it now to keep your account secure.') }}
          </div>
          <form style="max-width: 420px" @submit.prevent="submitPassword">
            <div class="form-field">
              <label class="form-label" for="old-password">{{ pick('原密码', 'Current password') }}</label>
              <input id="old-password" v-model="passwordForm.oldPassword" class="form-input" type="password" autocomplete="current-password" />
            </div>
            <div class="form-field">
              <label class="form-label" for="new-password">{{ pick('新密码', 'New password') }}</label>
              <input id="new-password" v-model="passwordForm.newPassword" class="form-input" type="password" :placeholder="pick('至少 6 个字符', 'At least 6 characters')" autocomplete="new-password" />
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
              <label class="form-label" for="confirm-password">{{ pick('确认新密码', 'Confirm new password') }}</label>
              <input id="confirm-password" v-model="passwordForm.confirm" class="form-input" type="password" autocomplete="new-password" />
            </div>
            <p v-if="passwordError" class="form-error">{{ passwordError }}</p>
            <p v-else-if="passwordSuccess" class="small" style="color: var(--success)">{{ passwordSuccess }}</p>
            <button type="submit" class="btn btn-primary" :disabled="passwordSaving">
              {{ passwordSaving ? pick('保存中…', 'Saving…') : pick('修改密码', 'Change password') }}
            </button>
          </form>
        </div>
      </div>
    </div>
  </div>
</template>
