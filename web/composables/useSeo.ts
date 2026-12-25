type Maybe<T> = T | (() => T)

export interface JsonLdObject {
  [key: string]: unknown
}

export interface SeoOptions {
  title: Maybe<string>
  description?: Maybe<string>
  path?: Maybe<string>
  image?: Maybe<string | undefined>
  type?: 'website' | 'article' | 'course'
  noindex?: boolean
  jsonLd?: Maybe<JsonLdObject | Array<JsonLdObject | null | undefined> | null | undefined>
}

function resolveValue<T>(value: Maybe<T>): T {
  return typeof value === 'function' ? (value as () => T)() : value
}

// useSeo sets title, description, canonical URL, Open Graph / Twitter card tags
// and optional JSON-LD structured data for a page.
export function useSeo(options: SeoOptions) {
  const config = useRuntimeConfig()
  const route = useRoute()

  const siteUrl = computed(() => {
    const configured = String(config.public.siteUrl || '').replace(/\/+$/, '')
    if (configured) return configured
    return import.meta.client ? window.location.origin : ''
  })

  const absolute = (value: string) => {
    if (/^https?:\/\//.test(value)) return value
    return `${siteUrl.value}${value.startsWith('/') ? value : `/${value}`}`
  }

  const canonical = computed(() => {
    const path = resolveValue(options.path) ?? route.path
    return absolute(path || '/')
  })

  useHead(() => {
    const title = resolveValue(options.title)
    const description = resolveValue(options.description) || ''
    const imageValue = resolveValue(options.image) || '/og-default.png'
    const image = absolute(imageValue)
    const meta: Array<Record<string, string>> = [
      { name: 'description', content: description },
      { property: 'og:site_name', content: 'BaldSquad' },
      { property: 'og:type', content: options.type === 'article' ? 'article' : 'website' },
      { property: 'og:title', content: title },
      { property: 'og:description', content: description },
      { property: 'og:url', content: canonical.value },
      { property: 'og:image', content: image },
      { name: 'twitter:card', content: 'summary_large_image' },
      { name: 'twitter:title', content: title },
      { name: 'twitter:description', content: description },
      { name: 'twitter:image', content: image }
    ]
    if (options.noindex) {
      meta.push({ name: 'robots', content: 'noindex, nofollow' })
    }

    const scripts: Array<Record<string, string>> = []
    const jsonLdRaw = resolveValue(options.jsonLd)
    const jsonLdList = Array.isArray(jsonLdRaw) ? jsonLdRaw : [jsonLdRaw]
    for (const item of jsonLdList) {
      if (!item) continue
      scripts.push({
        type: 'application/ld+json',
        innerHTML: JSON.stringify(item).replace(/</g, '\\u003c')
      })
    }

    return {
      title,
      link: [{ rel: 'canonical', href: canonical.value }],
      meta,
      script: scripts
    }
  })

  return { canonical, siteUrl }
}

export function buildBreadcrumbJsonLd(items: Array<{ name: string; path: string }>, siteUrl: string): JsonLdObject {
  return {
    '@context': 'https://schema.org',
    '@type': 'BreadcrumbList',
    itemListElement: items.map((item, index) => ({
      '@type': 'ListItem',
      position: index + 1,
      name: item.name,
      item: `${siteUrl}${item.path.startsWith('/') ? item.path : `/${item.path}`}`
    }))
  }
}

export function buildOrganizationJsonLd(siteUrl: string): JsonLdObject {
  return {
    '@context': 'https://schema.org',
    '@type': 'Organization',
    name: 'BaldSquad',
    url: siteUrl,
    logo: `${siteUrl}/favicon.svg`
  }
}

export function courseLevelLabel(level?: string, locale: 'zh' | 'en' = 'zh'): string {
  const en = locale === 'en'
  switch (level) {
    case 'beginner':
      return en ? 'Beginner' : '入门'
    case 'intermediate':
      return en ? 'Intermediate' : '进阶'
    case 'advanced':
      return en ? 'Advanced' : '高级'
    default:
      return level || ''
  }
}
