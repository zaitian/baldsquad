interface SitemapItem {
  path: string
  lastmod?: string
}

function escapeXml(value: string): string {
  return value
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&apos;')
}

function formatLastmod(value?: string): string {
  if (!value) return ''
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return ''
  return `<lastmod>${date.toISOString()}</lastmod>`
}

export default defineEventHandler(async (event) => {
  const config = useRuntimeConfig(event)
  const siteUrl = String(config.public.siteUrl || 'http://localhost:3000').replace(/\/+$/, '')
  const apiBase = String(config.apiProxyTarget || 'http://127.0.0.1:18080').replace(/\/+$/, '')

  let items: SitemapItem[] = []
  try {
    const res = await $fetch<{ items: SitemapItem[] }>(`${apiBase}/api/seo/sitemap`, { timeout: 5000 })
    items = Array.isArray(res?.items) ? res.items : []
  } catch {
    // 后端暂时不可用时仍返回合法的空 sitemap，避免被搜索引擎当作错误页
    items = []
  }

  const urls = items
    .filter((item) => item && typeof item.path === 'string')
    .map((item) => {
      const loc = `${siteUrl}${item.path.startsWith('/') ? item.path : `/${item.path}`}`
      return `  <url><loc>${escapeXml(loc)}</loc>${formatLastmod(item.lastmod)}</url>`
    })
    .join('\n')

  setHeader(event, 'Content-Type', 'application/xml; charset=utf-8')
  setHeader(event, 'Cache-Control', 'public, max-age=3600')
  return `<?xml version="1.0" encoding="UTF-8"?>\n<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">\n${urls}\n</urlset>\n`
})
