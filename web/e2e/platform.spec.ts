import { expect, test, type Page } from '@playwright/test'
import { waitForHydration } from './utils'

const ADMIN = { account: 'admin', password: 'admin123456' }

async function login(page: Page, account: string, password: string) {
  await page.goto('/login')
  await waitForHydration(page)
  await page.getByLabel('用户名或邮箱').fill(account)
  await page.getByLabel('密码').fill(password)
  await page.getByRole('button', { name: '登录', exact: true }).click()
  await expect(page).toHaveURL('/')
}

test.describe('M4 平台化能力', () => {
  test('多语言切换与站点主题 / 公告配置', async ({ page }) => {
    await page.goto('/')
    await waitForHydration(page)
    await expect(page.locator('.nav')).toContainText('首页')

    // 切换到英文：导航与首页文案变为英文，刷新后仍保持
    await page.locator('.lang-switch').click()
    await expect(page.locator('.nav')).toContainText('All Courses')
    await expect(page.locator('.nav')).toContainText('Learning Paths')
    await expect(page.locator('.hero-title')).toContainText('Learn coding with')
    await page.reload()
    await waitForHydration(page)
    await expect(page.locator('.nav')).toContainText('All Courses')

    // 前台其他页面也随语言切换为英文
    await page.goto('/courses')
    await waitForHydration(page)
    await expect(page.locator('h1.page-title')).toContainText('All Courses')
    await expect(page.locator('.filter-chip').first()).toContainText('All categories')
    await page.goto('/developers')
    await waitForHydration(page)
    await expect(page.locator('h1')).toContainText('Developer Docs')
    await page.locator('.lang-switch').click()
    await expect(page.locator('.nav')).toContainText('全部课程')

    // 管理员配置站点公告与主题预设
    await login(page, ADMIN.account, ADMIN.password)
    await page.goto('/admin/site')
    await waitForHydration(page)
    await page.getByPlaceholder('留空则不显示公告栏').fill('E2E 公告：新课程上线')
    await page.locator('.theme-card', { hasText: '森林绿' }).click()
    await page.getByRole('button', { name: '保存配置' }).click()
    await expect(page.locator('.el-message').last()).toContainText('站点配置已保存')

    await page.goto('/')
    await waitForHydration(page)
    await expect(page.locator('.site-announcement')).toContainText('E2E 公告：新课程上线')
    const theme = await page.locator('html').getAttribute('data-theme')
    expect(theme).toBe('emerald')
  })

  test('教师课程归属与内容审核流程', async ({ page, request, browser }) => {
    // 准备：通过 API 注册教师账号并由管理员设置角色
    const reg = await request.post('/api/auth/register', {
      data: { username: 'e2e_teacher', email: 'e2e_teacher@test.local', password: 'secret123' }
    })
    expect(reg.ok()).toBeTruthy()
    const teacherBody = await reg.json()
    const adminLogin = await request.post('/api/auth/login', { data: ADMIN })
    const adminToken = (await adminLogin.json()).token
    const roleRes = await request.put(`/api/admin/users/${teacherBody.user.id}`, {
      headers: { Authorization: `Bearer ${adminToken}` },
      data: { role: 'teacher' }
    })
    expect(roleRes.ok()).toBeTruthy()

    // 教师登录：后台仅显示「我的课程」，访问其他后台页面被重定向
    await login(page, 'e2e_teacher', 'secret123')
    await page.goto('/admin')
    await expect(page).toHaveURL(/\/admin\/courses/)
    await expect(page.locator('.admin-sidebar')).toContainText('我的课程')
    await expect(page.locator('.admin-sidebar')).not.toContainText('学习路径')
    await page.goto('/admin/users')
    await expect(page).toHaveURL(/\/admin\/courses/)

    // 新建课程（自动归属当前教师）
    await page.getByRole('button', { name: '+ 新建课程' }).click()
    const dialog = page.locator('.el-dialog')
    await dialog.locator('.el-select').first().click()
    await page.locator('.el-select-dropdown:visible .el-select-dropdown__item').first().click()
    await dialog.getByPlaceholder('例如：TypeScript 入门教程').fill('E2E 教师课程')
    await dialog.getByPlaceholder('小写字母、数字和短横线，例如 typescript').fill('e2e-teacher-course')
    await dialog.getByRole('button', { name: '保存' }).click()
    await expect(page.locator('.el-message').last()).toContainText('课程已创建')

    // 进入章节管理，提交一个「审核中」章节
    await page
      .locator('.el-table__row', { hasText: 'E2E 教师课程' })
      .first()
      .getByRole('link', { name: '章节管理' })
      .click()
    await expect(page).toHaveURL(/\/admin\/courses\/\d+/)
    await waitForHydration(page)
    await page.getByRole('button', { name: '+ 新建章节' }).click()
    const chDialog = page.locator('.el-dialog')
    await chDialog.getByPlaceholder('例如：条件与循环').fill('E2E 教师章节')
    await chDialog.getByPlaceholder('小写字母、数字和短横线，例如 control-flow').fill('intro')
    await chDialog.locator('.el-select').first().click()
    await page.locator('.el-select-dropdown:visible .el-select-dropdown__item', { hasText: '审核中' }).click()
    await chDialog.getByRole('button', { name: '创建并编辑内容' }).click()
    await expect(page).toHaveURL(/\/admin\/chapters\/\d+/)
    await waitForHydration(page)
    // 教师看不到「已发布」选项，且已默认切到审核中
    await page.getByRole('button', { name: '保存章节' }).click()
    await expect(page.locator('.el-message').last()).toContainText('章节已保存')

    // 管理员在「内容审核」通过章节
    const adminContext = await browser.newContext()
    const adminPage = await adminContext.newPage()
    await login(adminPage, ADMIN.account, ADMIN.password)
    await adminPage.goto('/admin/review')
    await waitForHydration(adminPage)
    const reviewRow = adminPage.locator('.el-table__row', { hasText: 'E2E 教师章节' })
    await expect(reviewRow).toBeVisible()
    await reviewRow.getByRole('button', { name: '通过' }).click()
    const box = adminPage.locator('.el-message-box')
    await box.locator('input').fill('内容完整，同意发布')
    await box.locator('.el-button--primary').click()
    await expect(adminPage.locator('.el-message').last()).toContainText('已审核通过并发布')
    await expect(adminPage.locator('.el-table__row', { hasText: 'E2E 教师章节' })).toHaveCount(0)

    // 通过后前台课程页可见该章节
    await page.goto('/course/e2e-teacher-course')
    await waitForHydration(page)
    await expect(page.locator('.chapter-row', { hasText: 'E2E 教师章节' })).toBeVisible()
    await adminContext.close()
  })

  test('开放 API 令牌、Webhooks 管理与 PWA 离线资源', async ({ page, request, browser }) => {
    // 注册并创建访问令牌
    await page.goto('/register')
    await waitForHydration(page)
    await page.getByLabel('用户名').fill('e2e_token_user')
    await page.getByLabel('密码', { exact: true }).fill('secret123')
    await page.getByLabel('确认密码').fill('secret123')
    await page.getByRole('button', { name: '注册并登录' }).click()
    await expect(page).toHaveURL('/')

    await page.goto('/me')
    await waitForHydration(page)
    await page.getByRole('button', { name: /开放 API/ }).click()
    // 默认只读令牌：可读取，但写入学习进度会被拒绝
    await page.getByPlaceholder('令牌名称，例如：CI 脚本 / 个人自动化').fill('E2E 令牌')
    await expect(page.locator('.token-scope-option', { hasText: 'read' })).toBeVisible()
    await page.getByRole('button', { name: '创建令牌' }).click()
    const tokenEl = page.locator('.token-new code')
    await expect(tokenEl).toBeVisible()
    const token = (await tokenEl.textContent())?.trim() || ''
    expect(token.startsWith('bs_')).toBeTruthy()
    await expect(page.locator('.token-item', { hasText: 'E2E 令牌' })).toBeVisible()
    await expect(page.locator('.token-item', { hasText: 'E2E 令牌' }).locator('.token-scope-tag').first()).toHaveText('read')

    // 令牌可用于调用受保护 API，只读令牌不能执行写操作
    const apiRes = await request.get('/api/me/learning', { headers: { Authorization: `Bearer ${token}` } })
    expect(apiRes.status()).toBe(200)
    const forbiddenRes = await request.post('/api/chapters/1/progress', {
      headers: { Authorization: `Bearer ${token}` },
      data: { completed: true }
    })
    expect(forbiddenRes.status()).toBe(403)

    // 创建带学习写权限的令牌，可写入学习进度
    await page.getByPlaceholder('令牌名称，例如：CI 脚本 / 个人自动化').fill('E2E 学习令牌')
    await page.locator('.token-scope-option', { hasText: 'learning:write' }).locator('input').check()
    await page.getByRole('button', { name: '创建令牌' }).click()
    await expect(tokenEl).not.toHaveText(token)
    const scopedToken = (await tokenEl.textContent())?.trim() || ''
    expect(scopedToken.startsWith('bs_')).toBeTruthy()
    const progressRes = await request.post('/api/chapters/1/progress', {
      headers: { Authorization: `Bearer ${scopedToken}` },
      data: { completed: true }
    })
    expect(progressRes.status()).toBe(200)

    // 开发者文档页展示权限范围、接口与 Webhook 事件
    await page.goto('/developers')
    await waitForHydration(page)
    await expect(page.locator('h1')).toContainText('开发者文档')
    await expect(page.locator('.dev-table', { hasText: 'learning:write' }).first()).toBeVisible()
    await expect(page.locator('.dev-table', { hasText: 'user.registered' }).first()).toBeVisible()
    await expect(page.locator('.dev-table', { hasText: 'chapter.completed' }).first()).toBeVisible()

    // 撤销令牌
    await page.goto('/me')
    await waitForHydration(page)
    await page.getByRole('button', { name: /开放 API/ }).click()
    await expect(page.locator('.token-item', { hasText: 'E2E 学习令牌' })).toBeVisible()
    page.once('dialog', (dialog) => dialog.accept())
    await page.locator('.token-item', { hasText: 'E2E 学习令牌' }).getByRole('button', { name: '撤销' }).click()
    await expect(page.locator('.token-item', { hasText: 'E2E 学习令牌' })).toHaveCount(0)
    const scopedRevokedRes = await request.post('/api/chapters/1/progress', {
      headers: { Authorization: `Bearer ${scopedToken}` },
      data: { completed: true }
    })
    expect(scopedRevokedRes.status()).toBe(401)
    page.once('dialog', (dialog) => dialog.accept())
    await page.locator('.token-item', { hasText: 'E2E 令牌' }).getByRole('button', { name: '撤销' }).click()
    await expect(page.locator('.token-item', { hasText: 'E2E 令牌' })).toHaveCount(0)
    const revokedRes = await request.get('/api/me/learning', { headers: { Authorization: `Bearer ${token}` } })
    expect(revokedRes.status()).toBe(401)

    // 管理员创建并删除 Webhook
    const adminContext = await browser.newContext()
    const adminPage = await adminContext.newPage()
    await login(adminPage, ADMIN.account, ADMIN.password)
    await adminPage.goto('/admin/webhooks')
    await waitForHydration(adminPage)
    await adminPage.getByRole('button', { name: '+ 新建 Webhook' }).click()
    const whDialog = adminPage.locator('.el-dialog')
    // 指向仅支持 GET 的接口，使测试投递稳定返回 404，便于验证失败日志与重试
    await whDialog.getByPlaceholder('https://example.com/hooks/baldsquad').fill('http://127.0.0.1:18080/api/health')
    await whDialog.getByRole('button', { name: '保存' }).click()
    await expect(adminPage.locator('.el-message').last()).toContainText('Webhook 已创建')
    const hookRow = adminPage.locator('.el-table__row', { hasText: 'http://127.0.0.1:18080/api/health' })
    await expect(hookRow).toBeVisible()

    // 测试投递失败后生成投递日志，可在日志弹窗中手动重试
    await hookRow.getByRole('button', { name: '发送测试' }).click()
    await expect(adminPage.locator('.el-message').last()).toContainText('测试通知送达失败')
    await hookRow.getByRole('button', { name: '投递日志' }).click()
    const logDialog = adminPage.locator('.el-dialog', { hasText: '投递日志' })
    await expect(logDialog.locator('.el-table__row').first()).toContainText('测试通知')
    await expect(logDialog.locator('.el-table__row').first()).toContainText('失败')
    await logDialog.getByRole('button', { name: '立即重试' }).first().click()
    await expect(adminPage.locator('.el-message').last()).toContainText('重试仍未成功')
    await logDialog.locator('.el-dialog__headerbtn').click()
    await expect(logDialog).toBeHidden()

    await hookRow.getByRole('button', { name: '删除' }).click()
    await adminPage.locator('.el-message-box .el-button--primary').click()
    await expect(adminPage.locator('.el-message').last()).toContainText('Webhook 已删除')
    await adminContext.close()

    // PWA：manifest、service worker 与离线页可用
    const manifestRes = await request.get('/manifest.webmanifest')
    expect(manifestRes.status()).toBe(200)
    const manifest = await manifestRes.json()
    expect(manifest.short_name).toBe('BaldSquad')
    expect(manifest.icons.length).toBeGreaterThanOrEqual(2)
    const swRes = await request.get('/sw.js')
    expect(swRes.status()).toBe(200)
    const swText = await swRes.text()
    expect(swText).toContain('baldsquad-v1')
    expect(swText).toContain('/offline')
    await page.goto('/offline')
    await waitForHydration(page)
    await expect(page.locator('.state-block')).toContainText('当前处于离线状态')
  })
})
