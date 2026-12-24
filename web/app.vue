<script setup lang="ts">
import 'highlight.js/styles/github.css'

const route = useRoute()
const { trackPageView } = useAnalytics()

if (import.meta.client) {
  watch(
    () => route.fullPath,
    () => {
      if (route.path.startsWith('/admin')) return
      trackPageView(route.path)
    },
    { immediate: true }
  )
}
</script>

<template>
  <div>
    <NuxtLayout>
      <NuxtPage />
    </NuxtLayout>
  </div>
</template>
