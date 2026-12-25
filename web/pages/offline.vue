<script setup lang="ts">
const { pick } = useLocale()

useHead({
  title: () => `${pick('离线阅读', 'Offline Reading')} - BaldSquad`,
  meta: [{ name: 'robots', content: 'noindex, nofollow' }]
})
</script>

<template>
  <div class="container section offline-page">
    <StateBlock
      type="empty"
      icon="📡"
      :title="pick('当前处于离线状态', 'You are offline')"
      :description="pick('你之前访问过的章节页面与课程目录仍可继续阅读；联网后刷新页面即可加载最新内容。', 'Chapters and course pages you visited earlier are still available; refresh once you are back online to load the latest content.')"
    >
      <template #action>
        <NuxtLink to="/" class="btn btn-primary">{{ pick('返回首页', 'Back to home') }}</NuxtLink>
        <NuxtLink to="/courses" class="btn btn-outline">{{ pick('浏览全部课程', 'Browse all courses') }}</NuxtLink>
      </template>
    </StateBlock>
    <p class="muted small offline-tip">
      {{ pick('提示：安装为应用后（浏览器「添加到主屏幕 / 安装应用」），即使断网也能打开已缓存的教程内容。', 'Tip: install the app (Add to Home Screen / Install App) to open cached tutorials even without a network connection.') }}
    </p>
  </div>
</template>
