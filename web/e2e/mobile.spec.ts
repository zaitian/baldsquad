import { expect, test } from '@playwright/test'
import { assertNoHorizontalOverflow, waitForHydration } from './utils'

test.use({ viewport: { width: 375, height: 812 } })

test.describe('375px 移动端走查', () => {
  const paths = ['/', '/courses', '/course/javascript', '/search?q=JavaScript', '/learn/javascript/variables']

  for (const path of paths) {
    test(`${path} 无横向溢出`, async ({ page }) => {
      await page.goto(path)
      await waitForHydration(page)
      await expect(page.locator('footer.site-footer')).toBeVisible()
      await assertNoHorizontalOverflow(page)
    })
  }

  test('学习页目录抽屉可打开并跳转', async ({ page }) => {
    await page.goto('/learn/javascript/variables')
    await waitForHydration(page)
    const toggle = page.locator('.learn-mobile-bar button')
    await expect(toggle).toBeVisible()
    await toggle.click()

    const drawer = page.locator('.learn-sidebar.open')
    await expect(drawer).toBeVisible()
    await drawer.getByRole('link', { name: /循环与数组/ }).first().click()
    await expect(page).toHaveURL(/\/learn\/javascript\//)
    await expect(page.locator('.learn-sidebar.open')).toHaveCount(0)
  })

  test('后台课程表格可横向滚动且页面不溢出', async ({ page }) => {
    await page.goto('/login')
    await waitForHydration(page)
    await page.getByLabel('用户名或邮箱').fill('admin')
    await page.getByLabel('密码').fill('admin123456')
    await page.getByRole('button', { name: '登录', exact: true }).click()
    await expect(page).toHaveURL('/')

    await page.goto('/admin/courses')
    await waitForHydration(page)
    const card = page.locator('.admin-card').first()
    await expect(card.locator('.el-table')).toBeVisible()
    const scrollable = await card.evaluate((el) => el.scrollWidth > el.clientWidth)
    expect(scrollable).toBe(true)
    await assertNoHorizontalOverflow(page)
  })
})
