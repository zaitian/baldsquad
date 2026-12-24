<script setup lang="ts">
import { ElMessage } from 'element-plus'

const { api } = useApi()
const keyword = ref('')
const appliedKeyword = ref('')

const { data, pending } = await useAsyncData(
  () => `my-notes-${appliedKeyword.value}`,
  () => api<any>('/me/notes', { query: { keyword: appliedKeyword.value || undefined } })
)

const groups = computed<any[]>(() => data.value?.groups || [])

function search() {
  appliedKeyword.value = keyword.value.trim()
}

function clearSearch() {
  keyword.value = ''
  appliedKeyword.value = ''
}

async function exportMarkdown() {
  try {
    const blob = await api<any>('/me/notes/export', { responseType: 'blob' })
    const url = URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = `notes-${new Date().toISOString().slice(0, 10)}.md`
    link.click()
    URL.revokeObjectURL(url)
    ElMessage.success('笔记已开始下载')
  } catch (err) {
    ElMessage.error(getErrorMessage(err, '导出失败'))
  }
}
</script>

<template>
  <div class="panel" style="margin-top: 0">
    <div class="panel-head" style="flex-wrap: wrap; gap: 10px">
      <span>📝 我的笔记</span>
      <div style="display: flex; gap: 8px; flex-wrap: wrap; align-items: center">
        <form class="notes-search" @submit.prevent="search">
          <input v-model="keyword" type="search" placeholder="搜索笔记、章节或课程…" aria-label="搜索笔记" />
          <button type="submit" class="btn btn-outline btn-sm">搜索</button>
        </form>
        <button type="button" class="btn btn-outline btn-sm" @click="exportMarkdown">导出 Markdown</button>
      </div>
    </div>

    <div class="panel-body">
      <StateBlock v-if="pending" type="loading" compact title="正在加载笔记…" />
      <StateBlock
        v-else-if="appliedKeyword && !groups.length"
        type="empty"
        compact
        icon="🔍"
        title="没有找到匹配的笔记"
        description="换个关键词试试，或清空搜索查看全部笔记"
      >
        <template #action>
          <button type="button" class="btn btn-outline btn-sm" @click="clearSearch">清空搜索</button>
        </template>
      </StateBlock>
      <StateBlock
        v-else-if="!groups.length"
        type="empty"
        compact
        icon="📝"
        title="还没有笔记"
        description="在教程页面记录你的学习心得吧"
      />
      <template v-else>
        <div v-for="group in groups" :key="group.course_id" class="note-group">
          <div class="note-group-title">
            <span>{{ group.course_title }}</span>
            <span class="muted small">{{ group.notes.length }} 条</span>
          </div>
          <NuxtLink
            v-for="note in group.notes"
            :key="note.id"
            :to="`/learn/${group.course_slug}/${note.chapter_slug}`"
            class="note-card"
          >
            <div class="note-card-head">
              <span class="note-chapter">{{ note.chapter_title }}</span>
              <span class="muted small">{{ new Date(note.updated_at).toLocaleDateString('zh-CN') }}</span>
            </div>
            <div class="note-content">{{ note.content }}</div>
            <div class="muted small" style="margin-top: 6px">点击进入章节编辑笔记 →</div>
          </NuxtLink>
        </div>
      </template>
    </div>
  </div>
</template>
