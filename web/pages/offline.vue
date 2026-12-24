<script setup lang="ts">
useHead({
  title: '离线阅读 - BaldSquad',
  meta: [{ name: 'robots', content: 'noindex, nofollow' }]
})
</script>

<template>
  <div class="container section offline-page">
    <StateBlock
      type="empty"
      icon="📡"
      title="当前处于离线状态"
      description="你之前访问过的章节页面与课程目录仍可继续阅读；联网后刷新页面即可加载最新内容。"
    >
      <template #action>
        <NuxtLink to="/" class="btn btn-primary">返回首页</NuxtLink>
        <NuxtLink to="/courses" class="btn btn-outline">浏览全部课程</NuxtLink>
      </template>
    </StateBlock>
    <p class="muted small offline-tip">
      提示：安装为应用后（浏览器「添加到主屏幕 / 安装应用」），即使断网也能打开已缓存的教程内容。
    </p>
  </div>
</template>
