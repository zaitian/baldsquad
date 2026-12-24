import { expect, test } from '@playwright/test'
import { waitForHydration } from './utils'

test.describe('学习主链路冒烟', () => {
  test('首页 → 课程 → 学习页 → 运行代码 → 测验', async ({ page }) => {
    await page.goto('/')
    await waitForHydration(page)
    await expect(page.getByRole('heading', { name: /学编程，从/ })).toBeVisible()

    await page.getByRole('link', { name: '全部课程' }).first().click()
    await expect(page).toHaveURL(/\/courses/)
    await expect(page.getByRole('heading', { name: '全部课程' })).toBeVisible()

    await page.getByRole('link', { name: /JavaScript 入门教程/ }).first().click()
    await expect(page).toHaveURL(/\/course\/javascript/)
    await expect(page.getByRole('heading', { name: 'JavaScript 入门教程' })).toBeVisible()

    await page.getByRole('link', { name: /变量与数据类型/ }).first().click()
    await expect(page).toHaveURL(/\/learn\/javascript\/variables/)

    const runButton = page.locator('.code-block[data-run="1"] [data-action="run"]').first()
    await expect(runButton).toBeVisible()
    await runButton.click()
    const output = page.locator('.code-output').first()
    await expect(output).toBeVisible()
    await expect(output).toContainText('运行成功')
    await expect(output).toContainText('小红')

    const quizPanel = page.locator('.panel', { hasText: '本节练习' })
    const questions = quizPanel.locator('.quiz-item')
    await expect(questions).toHaveCount(2)
    for (const question of await questions.all()) {
      // 两道题的正确答案都是第二个选项（let / string）
      await question.locator('.quiz-option').nth(1).click()
    }
    await quizPanel.getByRole('button', { name: '提交答案' }).click()
    await expect(quizPanel.locator('.quiz-score')).toContainText('得分：100 分')
  })
})
