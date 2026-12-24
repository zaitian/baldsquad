<script setup lang="ts">
import type { NuxtError } from '#app'

const props = defineProps<{ error: NuxtError }>()

const isNotFound = computed(() => props.error?.statusCode === 404)

function goHome() {
  clearError({ redirect: '/' })
}

useHead({
  title: () => `${isNotFound.value ? '页面不存在' : '出错了'} - BaldSquad`,
  meta: [
    { name: 'description', content: '页面不存在或暂时不可用，返回 BaldSquad 首页继续浏览编程教程。' },
    { name: 'robots', content: 'noindex, nofollow' }
  ]
})
</script>

<template>
  <div class="error-page">
    <div class="error-card">
      <div class="error-code">{{ error?.statusCode || 500 }}</div>
      <h1 class="error-title">{{ isNotFound ? '页面走丢了' : '页面出错了' }}</h1>
      <p class="error-desc">
        {{ isNotFound ? '你访问的页面不存在或已被移除，试试从首页重新开始吧。' : (error?.statusMessage || '服务暂时不可用，请稍后再试。') }}
      </p>
      <div class="error-actions">
        <button type="button" class="btn btn-primary" @click="goHome">返回首页</button>
        <NuxtLink to="/courses" class="btn btn-outline">浏览全部课程</NuxtLink>
      </div>
    </div>
  </div>
</template>
