import { expect, test } from '@playwright/test'
import { waitForHydration } from './utils'

test.describe('M3 学习路径与学习增强', () => {
  test('学习路径列表、路径详情与学习页路径位置', async ({ page }) => {
    await page.goto('/paths')
    await waitForHydration(page)
    await expect(page.getByRole('heading', { name: '学习路径' })).toBeVisible()

    const pathCard = page.locator('.path-card', { hasText: '前端工程师入门' })
    await expect(pathCard).toBeVisible()
    await pathCard.click()
    await expect(page).toHaveURL(/\/path\/frontend-engineer/)
    await expect(page.getByRole('heading', { name: '前端工程师入门' })).toBeVisible()
    await expect(page.locator('.path-course-card').first()).toBeVisible()

    await page.getByRole('link', { name: '开始学习' }).click()
    await expect(page).toHaveURL(/\/learn\/html\//)
    await expect(page.locator('.lesson-path-chip')).toContainText('学习路径：前端工程师入门')
    await expect(page.getByRole('heading', { name: '相关课程推荐' })).toBeVisible()
    await expect(page.locator('.learn-related-grid .course-card').first()).toBeVisible()
  })

  test('错题本、答题记录、学习打卡与笔记管理', async ({ page }) => {
    await page.goto('/register')
    await waitForHydration(page)
    await page.getByLabel('用户名').fill('e2e_m3_user')
    await page.getByLabel('密码', { exact: true }).fill('secret123')
    await page.getByLabel('确认密码').fill('secret123')
    await page.getByRole('button', { name: '注册并登录' }).click()
    await expect(page).toHaveURL('/')

    await page.goto('/learn/javascript/variables')
    await waitForHydration(page)

    // 答题记录：第一题答错，第二题答对 → 50 分
    const quizPanel = page.locator('.panel', { hasText: '本节练习' })
    const questions = quizPanel.locator('.quiz-item')
    await questions.nth(0).locator('.quiz-option').nth(0).click()
    await questions.nth(1).locator('.quiz-option').nth(1).click()
    await quizPanel.getByRole('button', { name: '提交答案' }).click()
    await expect(quizPanel.locator('.quiz-score')).toContainText('得分：50 分')
    await expect(quizPanel.locator('.panel-head')).toContainText('已作答 1 次 · 历史最佳 50 分')
    await expect(quizPanel.locator('.quiz-history')).toContainText('50 分')

    // 标记完成
    await page.getByRole('button', { name: '标记为已完成' }).click()
    await expect(page.getByRole('button', { name: '✓ 已完成本节' })).toBeVisible()

    // 保存笔记
    const notePanel = page.locator('.panel', { hasText: '我的笔记' })
    await notePanel.locator('textarea').fill('E2E 笔记内容 abc')
    await page.getByRole('button', { name: '保存笔记' }).click()
    await expect(page.getByText('笔记已保存 ✓')).toBeVisible()

    // 学习中心：打卡 + 错题本重做
    await page.goto('/me')
    await waitForHydration(page)
    await expect(page.locator('.checkin-stats')).toContainText('当前连续天数')
    await expect(page.locator('.checkin-stats')).toContainText('1')
    await expect(page.locator('.checkin-cell.active').first()).toBeVisible()

    await page.getByRole('button', { name: /错题本（1）/ }).click()
    const wrongItem = page.locator('.wrong-item').first()
    await expect(wrongItem).toContainText('下列哪个关键字声明的变量可以重新赋值？')
    await wrongItem.locator('.quiz-option').nth(1).click()
    await wrongItem.getByRole('button', { name: '提交重做' }).click()
    await expect(page.locator('.state-block', { hasText: '错题本是空的' })).toBeVisible()

    // 笔记管理：搜索 / 无结果 / 导出 Markdown
    await page.getByRole('button', { name: /我的笔记（1）/ }).click()
    await expect(page.locator('.note-card')).toContainText('E2E 笔记内容 abc')
    await page.locator('.notes-search input').fill('abc')
    await page.locator('.notes-search button').click()
    await expect(page.locator('.note-card')).toContainText('E2E 笔记内容 abc')
    await page.locator('.notes-search input').fill('no-such-note-xyz')
    await page.locator('.notes-search button').click()
    await expect(page.locator('.state-block', { hasText: '没有找到匹配的笔记' })).toBeVisible()

    const [download] = await Promise.all([
      page.waitForEvent('download'),
      page.getByRole('button', { name: '导出 Markdown' }).click()
    ])
    expect(download.suggestedFilename()).toMatch(/^notes-\d{4}-\d{2}-\d{2}\.md$/)
  })
})
