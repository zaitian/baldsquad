import { expect, type Page } from '@playwright/test'

// Nuxt 在客户端完成 hydration 前，按钮点击不会触发 Vue 事件；等待 Vue 应用挂载完成后再交互
export async function waitForHydration(page: Page) {
  await page.waitForFunction(
    () => {
      const root = document.querySelector('#__nuxt') as (HTMLElement & { __vue_app__?: unknown }) | null
      return !!root?.__vue_app__
    },
    undefined,
    { timeout: 30_000 }
  )
  await page.waitForLoadState('networkidle', { timeout: 5_000 }).catch(() => {})
}

export async function assertNoHorizontalOverflow(page: Page) {
  const overflow = await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth)
  expect(overflow).toBeLessThanOrEqual(1)
}
