<script setup lang="ts">
definePageMeta({
  middleware: 'auth'
})

const { api } = useApi()
const { user, changePassword } = useAuth()
const activeTab = ref<'progress' | 'favorites' | 'notes' | 'wrong'>('progress')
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

const tabs = computed(() => [
  { key: 'progress' as const, label: '学习进度', count: data.value?.progress?.length || 0 },
  { key: 'favorites' as const, label: '我的收藏', count: data.value?.favorites?.length || 0 },
  { key: 'notes' as const, label: '我的笔记', count: data.value?.notes?.length || 0 },
  { key: 'wrong' as const, label: '错题本', count: wrongCount.value }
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
        <WrongBook v-else @update:count="wrongOverride = $event" />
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
