import { expect, test } from '@playwright/test'
import { waitForHydration } from './utils'

test.describe('M4 SEO 与增长', () => {
  test('robots.txt 与 sitemap.xml 可访问且包含主要页面', async ({ request }) => {
    const robots = await request.get('/robots.txt')
    expect(robots.status()).toBe(200)
    expect(robots.headers()['content-type']).toContain('text/plain')
    const robotsText = await robots.text()
    expect(robotsText).toContain('Disallow: /admin')
    expect(robotsText).toContain('Sitemap:')
    expect(robotsText).toContain('/sitemap.xml')

    const sitemap = await request.get('/sitemap.xml')
    expect(sitemap.status()).toBe(200)
    expect(sitemap.headers()['content-type']).toContain('xml')
    const xml = await sitemap.text()
    expect(xml).toContain('<urlset')
    expect(xml).toContain('/course/javascript')
    expect(xml).toContain('/learn/javascript/variables')
    expect(xml).toContain('/path/frontend-engineer')
    expect(xml).toContain('<lastmod>')
  })

  test('课程页与章节页输出 canonical、OG 卡片与 JSON-LD 结构化数据', async ({ page }) => {
    await page.goto('/course/javascript')
    await waitForHydration(page)
    await expect(page).toHaveTitle(/JavaScript 入门教程/)
    const canonical = await page.locator('link[rel="canonical"]').getAttribute('href')
    expect(canonical).toMatch(/\/course\/javascript$/)
    await expect(page.locator('meta[property="og:title"]')).toHaveAttribute('content', /JavaScript 入门教程/)
    await expect(page.locator('meta[property="og:type"]')).toHaveAttribute('content', 'website')
    await expect(page.locator('meta[name="twitter:card"]')).toHaveAttribute('content', 'summary_large_image')
    const courseLd = JSON.parse((await page.locator('script[type="application/ld+json"]').first().textContent()) || '{}')
    expect(courseLd['@type']).toBe('Course')
    expect(courseLd.name).toContain('JavaScript')
    const ldTexts = await page.locator('script[type="application/ld+json"]').allTextContents()
    expect(ldTexts.some((text) => text.includes('"BreadcrumbList"'))).toBeTruthy()

    await page.goto('/learn/javascript/variables')
    await waitForHydration(page)
    const chapterLd = JSON.parse((await page.locator('script[type="application/ld+json"]').first().textContent()) || '{}')
    expect(chapterLd['@type']).toBe('Article')
    expect(chapterLd.headline).toContain('变量')
    expect(await page.locator('link[rel="canonical"]').getAttribute('href')).toMatch(/\/learn\/javascript\/variables$/)
    await expect(page.locator('meta[property="og:type"]')).toHaveAttribute('content', 'article')

    await page.goto('/search?q=JavaScript')
    await waitForHydration(page)
    await expect(page.locator('meta[name="robots"]')).toHaveAttribute('content', /noindex/)
  })

  test('不存在的课程 / 章节返回 404 状态码', async ({ request }) => {
    const course = await request.get('/course/no-such-course-xyz')
    expect(course.status()).toBe(404)
    const chapter = await request.get('/learn/javascript/no-such-chapter-xyz')
    expect(chapter.status()).toBe(404)
    const path = await request.get('/path/no-such-path-xyz')
    expect(path.status()).toBe(404)
  })
})
