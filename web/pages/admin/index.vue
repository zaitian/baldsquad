<script setup lang="ts">
import { ElMessage } from 'element-plus'

definePageMeta({
  layout: 'admin',
  middleware: 'admin'
})

const { pick } = useLocale()
const { api } = useApi()
const { data, pending, refresh } = await useAsyncData('admin-stats', () => api<any>('/admin/stats'))
const syncing = ref(false)
const syncIssues = ref<any[]>([])
const syncErrorCount = computed(() => syncIssues.value.filter((issue) => issue.severity === 'error').length)
const syncWarningCount = computed(() => syncIssues.value.filter((issue) => issue.severity !== 'error').length)

async function syncContent() {
  syncing.value = true
  try {
    const res = await api<any>('/admin/sync-content', { method: 'POST' })
    syncIssues.value = res.issues || []
    const issueCount = syncIssues.value.length
    const summary = pick(
      `同步完成：分类 ${res.categories}、课程 ${res.courses}、章节 ${res.chapters}、题目 ${res.quizzes}${issueCount ? `，校验提示 ${issueCount} 条` : ''}`,
      `Sync complete: ${res.categories} categories, ${res.courses} courses, ${res.chapters} chapters, ${res.quizzes} quizzes${issueCount ? `, ${issueCount} validation issues` : ''}`
    )
    if (syncErrorCount.value > 0) {
      ElMessage.warning(summary)
    } else {
      ElMessage.success(summary)
    }
    await refresh()
  } catch (err) {
    ElMessage.error(getErrorMessage(err, pick('同步失败', 'Sync failed')))
  } finally {
    syncing.value = false
  }
}

const statCards = computed(() => {
  const s = data.value?.stats || {}
  return [
    { label: pick('注册用户', 'Registered users'), value: s.users || 0, icon: '👥' },
    { label: pick('课程数量', 'Courses'), value: s.courses || 0, icon: '📚' },
    { label: pick('章节数量', 'Chapters'), value: s.chapters || 0, icon: '📄' },
    { label: pick('评论数量', 'Comments'), value: s.comments || 0, icon: '💬' },
    { label: pick('代码运行次数', 'Code runs'), value: s.runs || 0, icon: '▶️' },
    { label: pick('测验作答次数', 'Quiz attempts'), value: s.quiz_attempts || 0, icon: '🧩' },
    { label: pick('课程收藏', 'Course favorites'), value: s.favorites || 0, icon: '⭐' },
    { label: pick('章节完成记录', 'Chapter completions'), value: s.completed || 0, icon: '✅' }
  ]
})

useHead({ title: () => pick('数据概览 - BaldSquad 后台', 'Overview - BaldSquad Admin') })
</script>

<template>
  <div>
    <div class="admin-toolbar">
      <div>
        <h2 style="margin: 0; font-size: 19px">{{ pick('数据概览', 'Overview') }}</h2>
        <p class="muted small" style="margin: 2px 0 0">{{ pick('查看平台整体运营数据，并可同步 Markdown 教程内容', 'View overall platform metrics and sync Markdown tutorial content') }}</p>
      </div>
      <button class="btn btn-primary" :disabled="syncing" @click="syncContent">
        {{ syncing ? pick('同步中…', 'Syncing…') : pick('🔄 同步 Markdown 内容', '🔄 Sync Markdown content') }}
      </button>
    </div>

    <div v-if="syncIssues.length" class="admin-card" style="margin-bottom: 20px">
      <div class="admin-toolbar" style="margin-bottom: 10px">
        <div>
          <h3 style="margin: 0; font-size: 15px">{{ pick('最近一次同步校验报告', 'Latest sync validation report') }}</h3>
          <p class="muted small" style="margin: 2px 0 0">
            {{ pick(`共 ${syncIssues.length} 条提示（错误 ${syncErrorCount} 条，警告 ${syncWarningCount} 条）`, `${syncIssues.length} issues (${syncErrorCount} errors, ${syncWarningCount} warnings)`) }}
          </p>
        </div>
        <button class="btn btn-ghost btn-sm" @click="syncIssues = []">{{ pick('关闭报告', 'Close report') }}</button>
      </div>
      <div v-for="(issue, index) in syncIssues" :key="index" class="sync-issue" :class="issue.severity">
        <span class="sync-issue-tag">{{ issue.severity === 'error' ? pick('错误', 'Error') : pick('警告', 'Warning') }}</span>
        <code class="sync-issue-path">{{ issue.path }}</code>
        <span>{{ issue.message }}</span>
      </div>
    </div>

    <StateBlock v-if="pending" type="loading" :title="pick('正在加载数据概览…', 'Loading overview…')" />

    <template v-else>
      <div class="stat-grid" style="grid-template-columns: repeat(4, 1fr); margin-bottom: 20px">
        <div v-for="card in statCards" :key="card.label" class="stat-card">
          <div style="display: flex; align-items: center; justify-content: space-between">
            <div class="value">{{ card.value }}</div>
            <span style="font-size: 20px">{{ card.icon }}</span>
          </div>
          <div class="label">{{ card.label }}</div>
        </div>
      </div>

      <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 20px">
        <div class="admin-card">
          <h3 style="margin: 0 0 14px; font-size: 15px">{{ pick('🔥 热门课程（按完成人数）', '🔥 Popular courses (by completions)') }}</h3>
          <div v-if="data?.popular_courses?.length">
            <div
              v-for="(course, index) in data.popular_courses"
              :key="course.id"
              style="display: flex; align-items: center; justify-content: space-between; padding: 9px 0; border-bottom: 1px solid var(--border)"
            >
              <div>
                <span class="muted" style="margin-right: 8px">{{ index + 1 }}.</span>
                <NuxtLink :to="`/course/${course.slug}`" target="_blank" style="color: var(--primary)">{{ course.title }}</NuxtLink>
              </div>
              <span class="tag">{{ pick(`${course.completed} 人完成`, `${course.completed} completed`) }}</span>
            </div>
          </div>
          <div v-else class="muted small">{{ pick('暂无学习数据', 'No learning data yet') }}</div>
        </div>

        <div class="admin-card">
          <h3 style="margin: 0 0 14px; font-size: 15px">{{ pick('🆕 最新注册用户', '🆕 Newest users') }}</h3>
          <div v-if="data?.recent_users?.length">
            <div
              v-for="u in data.recent_users"
              :key="u.id"
              style="display: flex; align-items: center; justify-content: space-between; padding: 9px 0; border-bottom: 1px solid var(--border)"
            >
              <div style="display: flex; align-items: center; gap: 8px">
                <span class="user-avatar">{{ u.username.slice(0, 1).toUpperCase() }}</span>
                <span>{{ u.username }}</span>
                <span class="tag">{{ u.role === 'admin' ? pick('管理员', 'Admin') : pick('学员', 'Student') }}</span>
              </div>
              <span class="muted small">{{ new Date(u.created_at).toLocaleDateString('zh-CN') }}</span>
            </div>
          </div>
          <div v-else class="muted small">{{ pick('暂无用户', 'No users yet') }}</div>
        </div>

        <div class="admin-card" style="grid-column: span 2">
          <h3 style="margin: 0 0 14px; font-size: 15px">{{ pick('💬 最新评论', '💬 Latest comments') }}</h3>
          <div v-if="data?.recent_comments?.length">
            <div
              v-for="c in data.recent_comments"
              :key="c.id"
              style="padding: 10px 0; border-bottom: 1px solid var(--border)"
            >
              <div style="display: flex; justify-content: space-between; gap: 10px; font-size: 13px">
                <span><strong>{{ c.user?.username }}</strong> {{ pick(`评论了《${c.chapter_title || pick('未知章节', 'Unknown chapter')}》`, `commented on "${c.chapter_title || 'Unknown chapter'}"`) }}</span>
                <span class="muted">{{ new Date(c.created_at).toLocaleString('zh-CN', { hour12: false }) }}</span>
              </div>
              <div style="font-size: 14px; margin-top: 4px">{{ c.content }}</div>
            </div>
          </div>
          <div v-else class="muted small">{{ pick('暂无评论', 'No comments yet') }}</div>
        </div>
      </div>
    </template>
  </div>
</template>
