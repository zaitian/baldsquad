<script setup lang="ts">
import { ElMessage, ElMessageBox } from 'element-plus'

definePageMeta({
  layout: 'admin',
  middleware: 'admin'
})

const { api } = useApi()

const { data, pending, refresh } = await useAsyncData('admin-review-chapters', () => api<any>('/admin/review/chapters'))

async function approve(row: any) {
  let note = ''
  try {
    const res = await ElMessageBox.prompt('可填写审核说明（选填）', `审核通过：${row.title}`, {
      confirmButtonText: '通过并发布',
      cancelButtonText: '取消',
      inputPlaceholder: '例如：内容完整，同意发布'
    })
    note = res.value || ''
  } catch {
    return
  }
  try {
    await api(`/admin/review/chapters/${row.id}/approve`, { method: 'POST', body: { note } })
    ElMessage.success('已审核通过并发布')
    await refresh()
  } catch (err) {
    ElMessage.error(getErrorMessage(err, '操作失败'))
  }
}

async function reject(row: any) {
  let note = ''
  try {
    const res = await ElMessageBox.prompt('请填写退回修改意见', `退回修改：${row.title}`, {
      confirmButtonText: '退回修改',
      cancelButtonText: '取消',
      inputPlaceholder: '例如：请补充示例代码与练习题',
      inputValidator: (value: string) => (value && value.trim() ? true : '请填写审核意见')
    })
    note = res.value
  } catch {
    return
  }
  try {
    await api(`/admin/review/chapters/${row.id}/reject`, { method: 'POST', body: { note } })
    ElMessage.success('已退回修改')
    await refresh()
  } catch (err) {
    ElMessage.error(getErrorMessage(err, '操作失败'))
  }
}

function formatTime(value: string) {
  const d = new Date(value)
  if (Number.isNaN(d.getTime())) return value
  return d.toLocaleString('zh-CN', { hour12: false })
}

useHead({ title: '内容审核 - BaldSquad 后台' })
</script>

<template>
  <div>
    <div class="admin-toolbar">
      <div>
        <h2 style="margin: 0; font-size: 19px">内容审核</h2>
        <p class="muted small" style="margin: 2px 0 0">
          待审核 {{ data?.total || 0 }} 个章节 · 教师 / 助教提交的章节需审核通过后才会在前台展示
        </p>
      </div>
      <div style="display: flex; gap: 10px">
        <button class="btn btn-outline" @click="refresh()">刷新</button>
      </div>
    </div>

    <div class="admin-card">
      <el-table v-loading="pending" :data="data?.items || []" style="width: 100%" empty-text="暂无待审核章节">
        <el-table-column label="章节" min-width="260">
          <template #default="{ row }">
            <div style="font-weight: 600">{{ row.title }}</div>
            <div class="muted small">{{ row.summary || '（未填写简介）' }}</div>
          </template>
        </el-table-column>
        <el-table-column label="所属课程" min-width="180">
          <template #default="{ row }">
            <div>{{ row.course_title }}</div>
            <div class="muted small">{{ row.course_slug }}</div>
          </template>
        </el-table-column>
        <el-table-column label="归属教师" width="120">
          <template #default="{ row }">
            <span v-if="row.owner_name">{{ row.owner_name }}</span>
            <span v-else class="muted small">未分配</span>
          </template>
        </el-table-column>
        <el-table-column prop="quiz_count" label="题目数" width="80" />
        <el-table-column label="提交时间" width="170">
          <template #default="{ row }">{{ formatTime(row.updated_at) }}</template>
        </el-table-column>
        <el-table-column label="操作" width="260" fixed="right">
          <template #default="{ row }">
            <NuxtLink :to="`/admin/chapters/${row.id}`" target="_blank">
              <el-button link type="primary">查看内容</el-button>
            </NuxtLink>
            <el-button link type="success" @click="approve(row)">通过</el-button>
            <el-button link type="danger" @click="reject(row)">退回</el-button>
          </template>
        </el-table-column>
      </el-table>
    </div>
  </div>
</template>
