<script setup lang="ts">
const { register, user } = useAuth()

const form = reactive({ username: '', email: '', password: '', confirm: '' })
const loading = ref(false)
const error = ref('')

async function submit() {
  error.value = ''
  if (form.username.trim().length < 3) {
    error.value = '用户名至少需要 3 个字符'
    return
  }
  if (form.password.length < 6) {
    error.value = '密码至少需要 6 个字符'
    return
  }
  if (form.password !== form.confirm) {
    error.value = '两次输入的密码不一致'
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

useHead({ title: '注册 - BaldSquad' })
</script>

<template>
  <div class="auth-page">
    <div class="auth-card">
      <h1 class="auth-title">创建账号</h1>
      <p class="auth-sub">加入 BaldSquad，开启你的编程学习之旅</p>

      <form @submit.prevent="submit">
        <div class="form-field">
          <label class="form-label" for="username">用户名</label>
          <input id="username" v-model="form.username" class="form-input" type="text" placeholder="3-32 个字符" autocomplete="username" />
        </div>
        <div class="form-field">
          <label class="form-label" for="email">邮箱（选填）</label>
          <input id="email" v-model="form.email" class="form-input" type="email" placeholder="用于找回账号" autocomplete="email" />
        </div>
        <div class="form-field">
          <label class="form-label" for="password">密码</label>
          <input id="password" v-model="form.password" class="form-input" type="password" placeholder="至少 6 个字符" autocomplete="new-password" />
        </div>
        <div class="form-field">
          <label class="form-label" for="confirm">确认密码</label>
          <input id="confirm" v-model="form.confirm" class="form-input" type="password" placeholder="再次输入密码" autocomplete="new-password" />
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
