<script setup lang="ts">
import { ElMessage } from 'element-plus'

definePageMeta({
  layout: 'admin',
  middleware: 'admin'
})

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
    const summary = `同步完成：分类 ${res.categories}、课程 ${res.courses}、章节 ${res.chapters}、题目 ${res.quizzes}${issueCount ? `，校验提示 ${issueCount} 条` : ''}`
    if (syncErrorCount.value > 0) {
      ElMessage.warning(summary)
    } else {
      ElMessage.success(summary)
    }
    await refresh()
  } catch (err) {
    ElMessage.error(getErrorMessage(err, '同步失败'))
  } finally {
    syncing.value = false
  }
}

const statCards = computed(() => {
  const s = data.value?.stats || {}
  return [
    { label: '注册用户', value: s.users || 0, icon: '👥' },
    { label: '课程数量', value: s.courses || 0, icon: '📚' },
    { label: '章节数量', value: s.chapters || 0, icon: '📄' },
    { label: '评论数量', value: s.comments || 0, icon: '💬' },
    { label: '代码运行次数', value: s.runs || 0, icon: '▶️' },
    { label: '测验作答次数', value: s.quiz_attempts || 0, icon: '🧩' },
    { label: '课程收藏', value: s.favorites || 0, icon: '⭐' },
    { label: '章节完成记录', value: s.completed || 0, icon: '✅' }
  ]
})

useHead({ title: '数据概览 - BaldSquad 后台' })
</script>

<template>
  <div>
    <div class="admin-toolbar">
      <div>
        <h2 style="margin: 0; font-size: 19px">数据概览</h2>
        <p class="muted small" style="margin: 2px 0 0">查看平台整体运营数据，并可同步 Markdown 教程内容</p>
      </div>
      <button class="btn btn-primary" :disabled="syncing" @click="syncContent">
        {{ syncing ? '同步中…' : '🔄 同步 Markdown 内容' }}
      </button>
    </div>

    <div v-if="syncIssues.length" class="admin-card" style="margin-bottom: 20px">
      <div class="admin-toolbar" style="margin-bottom: 10px">
        <div>
          <h3 style="margin: 0; font-size: 15px">最近一次同步校验报告</h3>
          <p class="muted small" style="margin: 2px 0 0">
            共 {{ syncIssues.length }} 条提示（错误 {{ syncErrorCount }} 条，警告 {{ syncWarningCount }} 条）
          </p>
        </div>
        <button class="btn btn-ghost btn-sm" @click="syncIssues = []">关闭报告</button>
      </div>
      <div v-for="(issue, index) in syncIssues" :key="index" class="sync-issue" :class="issue.severity">
        <span class="sync-issue-tag">{{ issue.severity === 'error' ? '错误' : '警告' }}</span>
        <code class="sync-issue-path">{{ issue.path }}</code>
        <span>{{ issue.message }}</span>
      </div>
    </div>

    <StateBlock v-if="pending" type="loading" title="正在加载数据概览…" />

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
          <h3 style="margin: 0 0 14px; font-size: 15px">🔥 热门课程（按完成人数）</h3>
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
              <span class="tag">{{ course.completed }} 人完成</span>
            </div>
          </div>
          <div v-else class="muted small">暂无学习数据</div>
        </div>

        <div class="admin-card">
          <h3 style="margin: 0 0 14px; font-size: 15px">🆕 最新注册用户</h3>
          <div v-if="data?.recent_users?.length">
            <div
              v-for="u in data.recent_users"
              :key="u.id"
              style="display: flex; align-items: center; justify-content: space-between; padding: 9px 0; border-bottom: 1px solid var(--border)"
            >
              <div style="display: flex; align-items: center; gap: 8px">
                <span class="user-avatar">{{ u.username.slice(0, 1).toUpperCase() }}</span>
                <span>{{ u.username }}</span>
                <span class="tag">{{ u.role === 'admin' ? '管理员' : '学员' }}</span>
              </div>
              <span class="muted small">{{ new Date(u.created_at).toLocaleDateString('zh-CN') }}</span>
            </div>
          </div>
          <div v-else class="muted small">暂无用户</div>
        </div>

        <div class="admin-card" style="grid-column: span 2">
          <h3 style="margin: 0 0 14px; font-size: 15px">💬 最新评论</h3>
          <div v-if="data?.recent_comments?.length">
            <div
              v-for="c in data.recent_comments"
              :key="c.id"
              style="padding: 10px 0; border-bottom: 1px solid var(--border)"
            >
              <div style="display: flex; justify-content: space-between; gap: 10px; font-size: 13px">
                <span><strong>{{ c.user?.username }}</strong> 评论了《{{ c.chapter_title || '未知章节' }}》</span>
                <span class="muted">{{ new Date(c.created_at).toLocaleString('zh-CN', { hour12: false }) }}</span>
              </div>
              <div style="font-size: 14px; margin-top: 4px">{{ c.content }}</div>
            </div>
          </div>
          <div v-else class="muted small">暂无评论</div>
        </div>
      </div>
    </template>
  </div>
</template>
