<script setup lang="ts">
import type { NuxtError } from '#app'

const props = defineProps<{ error: NuxtError }>()

const { pick } = useLocale()
const isNotFound = computed(() => props.error?.statusCode === 404)

function goHome() {
  clearError({ redirect: '/' })
}

useHead({
  title: () => `${isNotFound.value ? pick('页面不存在', 'Page not found') : pick('出错了', 'Something went wrong')} - BaldSquad`,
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
      <h1 class="error-title">{{ isNotFound ? pick('页面走丢了', 'Page not found') : pick('页面出错了', 'Something went wrong') }}</h1>
      <p class="error-desc">
        {{ isNotFound
          ? pick('你访问的页面不存在或已被移除，试试从首页重新开始吧。', 'The page you requested does not exist or has been removed. Try starting again from the home page.')
          : (error?.statusMessage || pick('服务暂时不可用，请稍后再试。', 'The service is temporarily unavailable. Please try again later.')) }}
      </p>
      <div class="error-actions">
        <button type="button" class="btn btn-primary" @click="goHome">{{ pick('返回首页', 'Back to home') }}</button>
        <NuxtLink to="/courses" class="btn btn-outline">{{ pick('浏览全部课程', 'Browse all courses') }}</NuxtLink>
      </div>
    </div>
  </div>
</template>
