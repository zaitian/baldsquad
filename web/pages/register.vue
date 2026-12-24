<script setup lang="ts">
const { register, user } = useAuth()

const form = reactive({ username: '', email: '', password: '', confirm: '' })
const loading = ref(false)
const error = ref('')
const touched = reactive({ username: false, email: false, password: false, confirm: false })

const strength = computed(() => passwordStrength(form.password))

const fieldErrors = computed(() => {
  const errors: Record<string, string> = {}
  const username = form.username.trim()
  if (!username) {
    errors.username = '请输入用户名'
  } else if (username.length < 3 || username.length > 32) {
    errors.username = '用户名长度需要在 3-32 个字符之间'
  }
  if (form.email.trim() && !isValidEmail(form.email.trim())) {
    errors.email = '邮箱格式不正确，例如 name@example.com'
  }
  if (!form.password) {
    errors.password = '请输入密码'
  } else if (form.password.length < 6) {
    errors.password = '密码至少需要 6 个字符'
  } else if (form.password.length > 64) {
    errors.password = '密码不能超过 64 个字符'
  }
  if (!form.confirm) {
    errors.confirm = '请再次输入密码'
  } else if (form.confirm !== form.password) {
    errors.confirm = '两次输入的密码不一致'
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
    error.value = Object.values(fieldErrors.value)[0] || '请检查表单填写'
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
    error.value = getErrorMessage(err, '注册失败，请稍后再试')
  } finally {
    loading.value = false
  }
}

if (user.value) {
  await navigateTo('/')
}

useHead({
  title: '注册 - BaldSquad',
  meta: [{ name: 'robots', content: 'noindex, nofollow' }]
})
</script>

<template>
  <div class="auth-page">
    <div class="auth-card">
      <h1 class="auth-title">创建账号</h1>
      <p class="auth-sub">加入 BaldSquad，开启你的编程学习之旅</p>

      <form novalidate @submit.prevent="submit">
        <div class="form-field">
          <label class="form-label" for="username">用户名</label>
          <input
            id="username"
            v-model="form.username"
            class="form-input"
            :class="{ invalid: touched.username && fieldErrors.username }"
            type="text"
            placeholder="3-32 个字符"
            autocomplete="username"
            @blur="touched.username = true"
          />
          <p v-if="touched.username && fieldErrors.username" class="form-field-error">{{ fieldErrors.username }}</p>
        </div>
        <div class="form-field">
          <label class="form-label" for="email">邮箱（选填）</label>
          <input
            id="email"
            v-model="form.email"
            class="form-input"
            :class="{ invalid: touched.email && fieldErrors.email }"
            type="email"
            placeholder="用于找回账号"
            autocomplete="email"
            @blur="touched.email = true"
          />
          <p v-if="touched.email && fieldErrors.email" class="form-field-error">{{ fieldErrors.email }}</p>
        </div>
        <div class="form-field">
          <label class="form-label" for="password">密码</label>
          <input
            id="password"
            v-model="form.password"
            class="form-input"
            :class="{ invalid: touched.password && fieldErrors.password }"
            type="password"
            placeholder="至少 6 个字符"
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
          <p v-else class="form-hint">至少 6 个字符，建议混合字母、数字与符号</p>
          <p v-if="touched.password && fieldErrors.password" class="form-field-error">{{ fieldErrors.password }}</p>
        </div>
        <div class="form-field">
          <label class="form-label" for="confirm">确认密码</label>
          <input
            id="confirm"
            v-model="form.confirm"
            class="form-input"
            :class="{ invalid: touched.confirm && fieldErrors.confirm }"
            type="password"
            placeholder="再次输入密码"
            autocomplete="new-password"
            @blur="touched.confirm = true"
          />
          <p v-if="touched.confirm && fieldErrors.confirm" class="form-field-error">{{ fieldErrors.confirm }}</p>
        </div>
        <p v-if="error" class="form-error">{{ error }}</p>
        <button type="submit" class="btn btn-primary btn-block" :disabled="loading">
          {{ loading ? '注册中…' : '注册并登录' }}
        </button>
      </form>

      <div class="auth-foot">
        已有账号？<NuxtLink to="/login">立即登录</NuxtLink>
      </div>
    </div>
  </div>
</template>
