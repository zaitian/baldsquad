<script setup lang="ts">
const route = useRoute()
const { login, user } = useAuth()

const form = reactive({ account: '', password: '' })
const loading = ref(false)
const error = ref('')

async function submit() {
  error.value = ''
  if (!form.account.trim() || !form.password) {
    error.value = '请输入账号和密码'
    return
  }
  loading.value = true
  try {
    await login(form.account.trim(), form.password)
    const redirect = typeof route.query.redirect === 'string' ? route.query.redirect : '/'
    await navigateTo(redirect)
  } catch (err) {
    error.value = getErrorMessage(err, '登录失败，请检查账号和密码')
  } finally {
    loading.value = false
  }
}

if (user.value) {
  await navigateTo('/')
}

useHead({
  title: '登录 - BaldSquad',
  meta: [{ name: 'robots', content: 'noindex, nofollow' }]
})
</script>

<template>
  <div class="auth-page">
    <div class="auth-card">
      <h1 class="auth-title">欢迎回来 👋</h1>
      <p class="auth-sub">登录后可以保存学习进度、记录笔记并参与讨论</p>

      <form @submit.prevent="submit">
        <div class="form-field">
          <label class="form-label" for="account">用户名或邮箱</label>
          <input id="account" v-model="form.account" class="form-input" type="text" placeholder="请输入用户名或邮箱" autocomplete="username" />
        </div>
        <div class="form-field">
          <label class="form-label" for="password">密码</label>
          <input id="password" v-model="form.password" class="form-input" type="password" placeholder="请输入密码" autocomplete="current-password" />
        </div>
        <p v-if="error" class="form-error">{{ error }}</p>
        <button type="submit" class="btn btn-primary btn-block" :disabled="loading">
          {{ loading ? '登录中…' : '登录' }}
        </button>
      </form>

      <div class="auth-foot">
        还没有账号？<NuxtLink to="/register">免费注册</NuxtLink>
      </div>
      <div class="auth-foot" style="margin-top: 8px; color: var(--text-muted)">演示管理员账号：admin / admin123456</div>
    </div>
  </div>
</template>
