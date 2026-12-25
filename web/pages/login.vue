<script setup lang="ts">
const route = useRoute()
const { login, user } = useAuth()
const { t, pick } = useLocale()

const form = reactive({ account: '', password: '' })
const loading = ref(false)
const error = ref('')

async function submit() {
  error.value = ''
  if (!form.account.trim() || !form.password) {
    error.value = pick('请输入账号和密码', 'Please enter your account and password')
    return
  }
  loading.value = true
  try {
    await login(form.account.trim(), form.password)
    const redirect = typeof route.query.redirect === 'string' ? route.query.redirect : '/'
    await navigateTo(redirect)
  } catch (err) {
    error.value = getErrorMessage(err, pick('登录失败，请检查账号和密码', 'Sign in failed, please check your account and password'))
  } finally {
    loading.value = false
  }
}

if (user.value) {
  await navigateTo('/')
}

useHead({
  title: () => `${pick('登录', 'Sign in')} - BaldSquad`,
  meta: [{ name: 'robots', content: 'noindex, nofollow' }]
})
</script>

<template>
  <div class="auth-page">
    <div class="auth-card">
      <h1 class="auth-title">{{ t('auth.loginTitle') }}</h1>
      <p class="auth-sub">{{ t('auth.loginSub') }}</p>

      <form @submit.prevent="submit">
        <div class="form-field">
          <label class="form-label" for="account">{{ t('auth.accountLabel') }}</label>
          <input id="account" v-model="form.account" class="form-input" type="text" :placeholder="t('auth.accountPlaceholder')" autocomplete="username" />
        </div>
        <div class="form-field">
          <label class="form-label" for="password">{{ t('auth.passwordLabel') }}</label>
          <input id="password" v-model="form.password" class="form-input" type="password" :placeholder="t('auth.passwordPlaceholder')" autocomplete="current-password" />
        </div>
        <p v-if="error" class="form-error">{{ error }}</p>
        <button type="submit" class="btn btn-primary btn-block" :disabled="loading">
          {{ loading ? t('auth.loggingIn') : t('auth.loginButton') }}
        </button>
      </form>

      <div class="auth-foot">
        {{ t('auth.noAccount') }}<NuxtLink to="/register">{{ t('auth.goRegister') }}</NuxtLink>
      </div>
      <div class="auth-foot" style="margin-top: 8px; color: var(--text-muted)">{{ pick('演示管理员账号：admin / admin123456', 'Demo admin account: admin / admin123456') }}</div>
    </div>
  </div>
</template>
