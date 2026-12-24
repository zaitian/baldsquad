import { expect, test } from '@playwright/test'
import { waitForHydration } from './utils'

test.describe('M3 社区互动与搜索升级', () => {
  test('搜索高亮、类型/难度筛选与热门搜索', async ({ page }) => {
    await page.goto('/search?q=JavaScript')
    await waitForHydration(page)
    await expect(page.locator('.search-meta')).toContainText('找到')
    await expect(page.locator('.search-mark').first()).toBeVisible()

    // 仅看课程
    await page.getByRole('button', { name: '课程', exact: true }).click()
    await expect(page).toHaveURL(/type=course/)
    await expect(page.locator('.search-chapter-row')).toHaveCount(0)
    await expect(page.locator('.search-course-card').first()).toBeVisible()

    // 仅看章节 + 难度筛选
    await page.getByRole('button', { name: '章节', exact: true }).click()
    await expect(page).toHaveURL(/type=chapter/)
    await page.locator('select[aria-label="按难度筛选"]').selectOption('beginner')
    await expect(page).toHaveURL(/level=beginner/)
    await expect(page.locator('.search-chapter-row').first()).toBeVisible()

    // 无结果提示
    await page.goto('/search?q=no-such-keyword-xyz')
    await waitForHydration(page)
    await expect(page.locator('.state-block')).toContainText('没有找到')

    // 热门搜索词来自真实搜索记录
    await page.goto('/search')
    await waitForHydration(page)
    await expect(page.locator('.hot-keyword-chip').first()).toBeVisible()
  })

  test('评论楼中楼、@提及、消息通知与头像', async ({ page, browser }) => {
    // bob 先注册，随后 alice 在评论中 @bob
    const bobContext = await browser.newContext()
    const bobPage = await bobContext.newPage()
    await bobPage.goto('/register')
    await waitForHydration(bobPage)
    await bobPage.getByLabel('用户名').fill('e2e_m3b_bob')
    await bobPage.getByLabel('密码', { exact: true }).fill('secret123')
    await bobPage.getByLabel('确认密码').fill('secret123')
    await bobPage.getByRole('button', { name: '注册并登录' }).click()
    await expect(bobPage).toHaveURL('/')

    await page.goto('/register')
    await waitForHydration(page)
    await page.getByLabel('用户名').fill('e2e_m3b_alice')
    await page.getByLabel('密码', { exact: true }).fill('secret123')
    await page.getByLabel('确认密码').fill('secret123')
    await page.getByRole('button', { name: '注册并登录' }).click()
    await expect(page).toHaveURL('/')

    // 学习页发表评论并 @bob
    await page.goto('/learn/javascript/variables')
    await waitForHydration(page)
    await page.locator('#comment-input').fill('E2E 第一条评论 @e2e_m3b_bob 来看看')
    await page.getByRole('button', { name: '发布评论' }).click()
    await expect(page.locator('.comment-item', { hasText: 'E2E 第一条评论' })).toBeVisible()

    // 敏感词拦截
    await page.locator('#comment-input').fill('加微信 领取免费资料')
    await page.getByRole('button', { name: '发布评论' }).click()
    await expect(page.locator('.comment-form .form-error')).toContainText('敏感词')
    await page.locator('#comment-input').fill('')

    // 头像设置（表情头像显示在个人中心与顶部导航）
    await page.goto('/me')
    await waitForHydration(page)
    await page.locator('.profile-panel .avatar-preset', { hasText: '🐱' }).click()
    await expect(page.locator('.profile-panel')).toContainText('头像已更新')
    await expect(page.locator('.profile-panel .user-avatar')).toHaveText('🐱')
    await expect(page.locator('.user-chip .user-avatar')).toHaveText('🐱')

    // bob 收到 @ 提及通知并标为已读
    await bobPage.goto('/messages')
    await waitForHydration(bobPage)
    const mentionItem = bobPage.locator('.message-item', { hasText: '有人提到了你' })
    await expect(mentionItem).toBeVisible()
    await expect(mentionItem).toContainText('e2e_m3b_alice')
    await expect(bobPage.locator('.nav-badge')).toBeVisible()
    await mentionItem.getByRole('button', { name: '标为已读' }).click()
    await expect(mentionItem).not.toHaveClass(/unread/)
    await expect(bobPage.locator('.nav-badge')).toHaveCount(0)

    // bob 回复 alice 的评论（@回复）
    await bobPage.goto('/learn/javascript/variables')
    await waitForHydration(bobPage)
    const aliceComment = bobPage.locator('.comment-item', { hasText: 'E2E 第一条评论' })
    await aliceComment.getByRole('button', { name: '回复' }).first().click()
    await bobPage.locator('#comment-input').fill('@e2e_m3b_alice 我也来了')
    await bobPage.getByRole('button', { name: '发布回复' }).click()
    const bobReply = bobPage.locator('.comment-children .comment-item', { hasText: '我也来了' })
    await expect(bobReply).toBeVisible()
    await expect(bobReply.locator('.comment-reply-to')).toContainText('回复 @e2e_m3b_alice')

    // alice 回复 bob 的回复（楼中楼）
    await page.goto('/learn/javascript/variables')
    await waitForHydration(page)
    const replyNode = page.locator('.comment-children .comment-item', { hasText: '我也来了' })
    await replyNode.getByRole('button', { name: '回复' }).first().click()
    await page.locator('#comment-input').fill('@e2e_m3b_bob 楼中楼回复')
    await page.getByRole('button', { name: '发布回复' }).click()
    const nested = page.locator('.comment-depth-2', { hasText: '楼中楼回复' })
    await expect(nested).toBeVisible()
    await expect(nested.locator('.comment-reply-to')).toContainText('回复 @e2e_m3b_bob')

    // alice 收到 bob 的回复通知，全部标为已读
    await page.goto('/messages')
    await waitForHydration(page)
    const replyNotice = page.locator('.message-item', { hasText: '收到新回复' })
    await expect(replyNotice).toBeVisible()
    await expect(replyNotice).toContainText('e2e_m3b_bob')
    await page.getByRole('button', { name: '全部标为已读' }).click()
    await expect(page.locator('.nav-badge')).toHaveCount(0)

    await bobContext.close()
  })
})
