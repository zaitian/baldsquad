export interface SiteConfig {
  site_name: string
  description: string
  footer_text: string
  announcement: string
  theme_preset: string
}

const defaults: SiteConfig = {
  site_name: 'BaldSquad',
  description: '面向编程初学者的在线教程学习平台',
  footer_text: '图文教程 · 在线运行代码 · 测验练习 · 学习进度记录',
  announcement: '',
  theme_preset: 'blue'
}

export function useSiteConfig() {
  const { api } = useApi()
  const siteConfig = useState<SiteConfig>('site_config', () => ({ ...defaults }))
  const loaded = useState<boolean>('site_config_loaded', () => false)

  async function loadSiteConfig(force = false) {
    if (loaded.value && !force) return siteConfig.value
    try {
      const res = await api<{ config: Partial<SiteConfig> }>('/site/config')
      if (res?.config) {
        siteConfig.value = { ...defaults, ...res.config }
      }
    } catch {
      // 站点配置获取失败时使用默认配置
    }
    loaded.value = true
    return siteConfig.value
  }

  const theme = computed(() => siteConfig.value.theme_preset || 'blue')

  return { siteConfig, loadSiteConfig, theme }
}
