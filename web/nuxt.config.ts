export default defineNuxtConfig({
  compatibilityDate: '2025-07-15',
  devtools: { enabled: false },
  modules: ['@element-plus/nuxt'],
  css: ['~/assets/css/main.css'],
  elementPlus: {
    importStyle: 'css'
  },
  runtimeConfig: {
    public: {
      apiBase: process.env.NUXT_PUBLIC_API_BASE || '/api'
    }
  },
  nitro: {
    routeRules: {
      '/api/**': {
        proxy: `${process.env.API_PROXY_TARGET || 'http://127.0.0.1:18080'}/api/**`
      }
    }
  },
  app: {
    head: {
      title: 'BaldSquad 编程学习教程',
      meta: [
        { name: 'description', content: 'BaldSquad 是一个面向编程初学者的在线教程学习平台，支持图文教程、在线运行代码、测验与学习进度记录。' },
        { name: 'viewport', content: 'width=device-width, initial-scale=1' }
      ],
      htmlAttrs: { lang: 'zh-CN' }
    }
  },
  typescript: {
    strict: true
  }
})
