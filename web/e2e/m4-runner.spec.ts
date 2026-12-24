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

test.describe('M4 代码运行器与运行记录', () => {
  test('在线运行代码后，后台可查看运行记录与统计', async ({ page }) => {
    await loginAdmin(page)

    await page.goto('/learn/javascript/variables')
    await waitForHydration(page)
    const runButton = page.locator('.code-block[data-run="1"] [data-action="run"]').first()
    await expect(runButton).toBeVisible()
    await runButton.click()
    const output = page.locator('.code-output').first()
    await expect(output).toContainText('运行成功')
    await expect(output).toContainText('小红')

    await page.goto('/admin/runs')
    await waitForHydration(page)
    await expect(page.getByRole('heading', { name: '代码运行' })).toBeVisible()
    await expect(page.locator('.stat-card', { hasText: '运行次数' })).toBeVisible()
    await expect(page.locator('.stat-card', { hasText: '成功率' })).toBeVisible()

    // 按语言统计表中出现 JavaScript
    await expect(page.locator('.admin-card', { hasText: '各语言运行情况' }).locator('.el-table__row', { hasText: 'JavaScript' })).toBeVisible()

    // 运行记录：按代码关键字搜索
    await page.getByPlaceholder('搜索代码内容').fill('console')
    await page.getByRole('button', { name: '搜索', exact: true }).click()
    const runRow = page.locator('.el-table__row', { hasText: 'console.log' }).first()
    await expect(runRow).toBeVisible()
    await expect(runRow).toContainText('成功')
    await expect(runRow).toContainText('admin')
  })
})
