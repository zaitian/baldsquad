// 仅在客户端生产构建中注册 Service Worker，避免开发环境缓存干扰调试。
export default defineNuxtPlugin(() => {
  if (!import.meta.client || !('serviceWorker' in navigator)) return
  if (!import.meta.env.PROD) return
  window.addEventListener('load', () => {
    navigator.serviceWorker.register('/sw.js').catch(() => {
      // 注册失败（例如非 HTTPS 环境）不影响页面正常使用
    })
  })
})
