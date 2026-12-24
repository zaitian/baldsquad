<script setup lang="ts">
import 'highlight.js/styles/github.css'

const route = useRoute()
const { trackPageView } = useAnalytics()
const { siteConfig, loadSiteConfig, theme } = useSiteConfig()
const { locale } = useLocale()

await loadSiteConfig()

useHead({
  htmlAttrs: {
    lang: () => (locale.value === 'en' ? 'en' : 'zh-CN'),
    'data-theme': () => theme.value
  }
})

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
