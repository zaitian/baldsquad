import { expect, test } from '@playwright/test'
import { waitForHydration } from './utils'

const ADMIN = { account: 'admin', password: 'admin123456' }

async function loginAdmin(page: import('@playwright/test').Page) {
  await page.goto('/login')
  await waitForHydration(page)
  await page.getByLabel('用户名或邮箱').fill(ADMIN.account)
  await page.getByLabel('密码').fill(ADMIN.password)
  await page.getByRole('button', { name: '登录', exact: true }).click()
  await expect(page).toHaveURL('/')
}

test.describe('后台内容生产工具', () => {
  test('章节编辑器：保存生成版本、图片上传、版本回滚', async ({ page }) => {
    await loginAdmin(page)

    await page.goto('/admin/courses')
    await waitForHydration(page)
    await page.locator('.el-table__row', { hasText: 'JavaScript 入门教程' }).first()
      .getByRole('link', { name: '章节管理' }).click()
    await expect(page).toHaveURL(/\/admin\/courses\/\d+/)
    await waitForHydration(page)

    await page.locator('.el-table__row', { hasText: '变量与数据类型' }).first()
      .getByRole('link', { name: '编辑内容' }).click()
    await expect(page).toHaveURL(/\/admin\/chapters\/\d+/)
    await waitForHydration(page)

    // 首次保存生成 v1 版本
    await page.getByRole('button', { name: '保存章节' }).click()
    await expect(page.locator('.el-message').last()).toContainText('章节已保存')
    await expect(page.locator('.version-row').first()).toContainText('v1')

    // 通过编辑器上传图片并插入 Markdown
    const png = Buffer.from(
      'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg==',
      'base64'
    )
    await page.locator('input[type="file"]').first().setInputFiles({ name: 'e2e.png', mimeType: 'image/png', buffer: png })
    await expect(page.locator('.el-message').last()).toContainText('图片已上传')
    const editor = page.locator('textarea.admin-editor')
    await expect(editor).toHaveValue(/\/api\/uploads\/[a-f0-9]+\.png/)
    const uploadUrl = (await editor.inputValue()).match(/\/api\/uploads\/[a-f0-9]+\.png/)?.[0]
    expect(uploadUrl).toBeTruthy()
    expect((await page.request.get(uploadUrl!)).status()).toBe(200)

    // 再次保存生成 v2
    await page.getByRole('button', { name: '保存章节' }).click()
    await expect(page.locator('.el-message').last()).toContainText('章节已保存')
    await expect(page.locator('.version-row').first()).toContainText('v2')

    // 回滚到 v1（不含刚上传的图片）
    await page.locator('.version-row', { hasText: 'v1' }).last().getByRole('button', { name: '回滚' }).click()
    await page.getByRole('button', { name: '确定回滚' }).click()
    await expect(page.locator('.el-message').last()).toContainText('已回滚到 v1')
    await expect(editor).not.toHaveValue(/\/api\/uploads\//)
    await expect(page.locator('.version-row').first()).toContainText('回滚到 v1')
  })

  test('运营报表展示与 CSV 导出', async ({ page }) => {
    // 先访问前台页面与无结果搜索，产生 PV 与搜索埋点
    const pvResponse = page.waitForResponse((res) => res.url().includes('/api/analytics/pageview') && res.request().method() === 'POST')
    await page.goto('/')
    await waitForHydration(page)
    await pvResponse

    await page.goto('/search?q=e2e-nonexistent-keyword')
    await waitForHydration(page)
    await expect(page.locator('.state-block')).toBeVisible()

    await loginAdmin(page)
    await page.goto('/admin/analytics')
    await waitForHydration(page)

    await expect(page.getByRole('heading', { name: '运营报表' })).toBeVisible()
    const pvCard = page.locator('.stat-card', { hasText: '页面浏览 PV' })
    await expect(pvCard.locator('.value')).not.toHaveText('0')
    await expect(page.locator('.admin-card', { hasText: '搜索无结果词' })).toContainText('e2e-nonexistent-keyword')

    const [download] = await Promise.all([
      page.waitForEvent('download'),
      page.getByRole('button', { name: '导出流量 CSV' }).click()
    ])
    expect(download.suggestedFilename()).toMatch(/^baldsquad-overview-\d{4}-\d{2}-\d{2}\.csv$/)
  })

  test('课程导出 zip 与重新导入', async ({ page }) => {
    await loginAdmin(page)

    await page.goto('/admin/courses')
    await waitForHydration(page)
    const row = page.locator('.el-table__row', { hasText: 'JavaScript 入门教程' }).first()
    await expect(row).toBeVisible()

    const [download] = await Promise.all([
      page.waitForEvent('download'),
      row.getByRole('button', { name: '导出' }).click()
    ])
    expect(download.suggestedFilename()).toBe('javascript.zip')
    const zipPath = await download.path()
    expect(zipPath).toBeTruthy()

    await page.locator('input[type="file"]').first().setInputFiles(zipPath!)
    await expect(page.locator('.el-message').last()).toContainText('导入完成')
    await expect(page.locator('.el-message').last()).toContainText('课程 1')
  })
})
