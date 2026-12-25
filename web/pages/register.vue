<script setup lang="ts">
const { register, user } = useAuth()
const { t, pick, locale } = useLocale()

const form = reactive({ username: '', email: '', password: '', confirm: '' })
const loading = ref(false)
const error = ref('')
const touched = reactive({ username: false, email: false, password: false, confirm: false })

const strength = computed(() => passwordStrength(form.password, locale.value))

const fieldErrors = computed(() => {
  const errors: Record<string, string> = {}
  const username = form.username.trim()
  if (!username) {
    errors.username = pick('请输入用户名', 'Please enter a username')
  } else if (username.length < 3 || username.length > 32) {
    errors.username = pick('用户名长度需要在 3-32 个字符之间', 'Username must be 3–32 characters long')
  }
  if (form.email.trim() && !isValidEmail(form.email.trim())) {
    errors.email = pick('邮箱格式不正确，例如 name@example.com', 'Invalid email format, e.g. name@example.com')
  }
  if (!form.password) {
    errors.password = pick('请输入密码', 'Please enter a password')
  } else if (form.password.length < 6) {
    errors.password = pick('密码至少需要 6 个字符', 'Password must be at least 6 characters')
  } else if (form.password.length > 64) {
    errors.password = pick('密码不能超过 64 个字符', 'Password cannot exceed 64 characters')
  }
  if (!form.confirm) {
    errors.confirm = pick('请再次输入密码', 'Please enter the password again')
  } else if (form.confirm !== form.password) {
    errors.confirm = pick('两次输入的密码不一致', 'Passwords do not match')
  }
  return errors
})

const formValid = computed(() => Object.keys(fieldErrors.value).length === 0)

async function submit() {
  error.value = ''
  touched.username = true
  touched.email = true
  touched.password = true
  touched.confirm = true
  if (!formValid.value) {
    error.value = Object.values(fieldErrors.value)[0] || pick('请检查表单填写', 'Please check the form')
    return
  }
  loading.value = true
  try {
    await register({
      username: form.username.trim(),
      email: form.email.trim() || undefined,
      password: form.password
    })
    await navigateTo('/')
  } catch (err) {
    error.value = getErrorMessage(err, pick('注册失败，请稍后再试', 'Registration failed, please try again later'))
  } finally {
    loading.value = false
  }
}

if (user.value) {
  await navigateTo('/')
}

useHead({
  title: () => `${pick('注册', 'Sign up')} - BaldSquad`,
  meta: [{ name: 'robots', content: 'noindex, nofollow' }]
})
</script>

<template>
  <div class="auth-page">
    <div class="auth-card">
      <h1 class="auth-title">{{ t('auth.registerTitle') }}</h1>
      <p class="auth-sub">{{ t('auth.registerSub') }}</p>

      <form novalidate @submit.prevent="submit">
        <div class="form-field">
          <label class="form-label" for="username">{{ t('auth.usernameLabel') }}</label>
          <input
            id="username"
            v-model="form.username"
            class="form-input"
            :class="{ invalid: touched.username && fieldErrors.username }"
            type="text"
            :placeholder="t('auth.usernamePlaceholder')"
            autocomplete="username"
            @blur="touched.username = true"
          />
          <p v-if="touched.username && fieldErrors.username" class="form-field-error">{{ fieldErrors.username }}</p>
        </div>
        <div class="form-field">
          <label class="form-label" for="email">{{ t('auth.emailLabel') }}</label>
          <input
            id="email"
            v-model="form.email"
            class="form-input"
            :class="{ invalid: touched.email && fieldErrors.email }"
            type="email"
            :placeholder="t('auth.emailPlaceholder')"
            autocomplete="email"
            @blur="touched.email = true"
          />
          <p v-if="touched.email && fieldErrors.email" class="form-field-error">{{ fieldErrors.email }}</p>
        </div>
        <div class="form-field">
          <label class="form-label" for="password">{{ t('auth.passwordLabel') }}</label>
          <input
            id="password"
            v-model="form.password"
            class="form-input"
            :class="{ invalid: touched.password && fieldErrors.password }"
            type="password"
            :placeholder="pick('至少 6 个字符', 'At least 6 characters')"
            autocomplete="new-password"
            @blur="touched.password = true"
          />
          <div v-if="form.password" class="password-meter">
            <div class="password-meter-bar">
              <span :style="{ width: `${Math.max(strength.score, 1) * 25}%`, background: strength.color }"></span>
            </div>
            <span class="password-meter-label" :style="{ color: strength.color }">
              {{ strength.label }} · {{ strength.hint }}
            </span>
          </div>
          <p v-else class="form-hint">{{ pick('至少 6 个字符，建议混合字母、数字与符号', 'At least 6 characters; mix letters, numbers and symbols') }}</p>
          <p v-if="touched.password && fieldErrors.password" class="form-field-error">{{ fieldErrors.password }}</p>
        </div>
        <div class="form-field">
          <label class="form-label" for="confirm">{{ t('auth.confirmLabel') }}</label>
          <input
            id="confirm"
            v-model="form.confirm"
            class="form-input"
            :class="{ invalid: touched.confirm && fieldErrors.confirm }"
            type="password"
            :placeholder="t('auth.confirmPlaceholder')"
            autocomplete="new-password"
            @blur="touched.confirm = true"
          />
          <p v-if="touched.confirm && fieldErrors.confirm" class="form-field-error">{{ fieldErrors.confirm }}</p>
        </div>
        <p v-if="error" class="form-error">{{ error }}</p>
        <button type="submit" class="btn btn-primary btn-block" :disabled="loading">
          {{ loading ? t('auth.registering') : t('auth.registerButton') }}
        </button>
      </form>

      <div class="auth-foot">
        {{ t('auth.hasAccount') }}<NuxtLink to="/login">{{ t('auth.goLogin') }}</NuxtLink>
      </div>
    </div>
  </div>
</template>
