<script setup lang="ts">
import { ElMessage, ElMessageBox } from 'element-plus'

definePageMeta({
  layout: 'admin',
  middleware: 'admin'
})

const { api } = useApi()
const status = ref('')
const keyword = ref('')
const appliedKeyword = ref('')
const page = ref(1)
const pageSize = 20

const { data, pending, refresh } = await useAsyncData(
  () => `admin-comments-${page.value}-${status.value}-${appliedKeyword.value}`,
  () =>
    api<any>('/admin/comments', {
      query: {
        page: page.value,
        page_size: pageSize,
        status: status.value || undefined,
        keyword: appliedKeyword.value || undefined
      }
    })
)

function search() {
  const next = keyword.value.trim()
  const keyChanged = next !== appliedKeyword.value || page.value !== 1
  page.value = 1
  appliedKeyword.value = next
  if (!keyChanged) refresh()
}

async function toggleStatus(row: any) {
  const next = row.status === 'visible' ? 'hidden' : 'visible'
  try {
    await api(`/admin/comments/${row.id}/status`, { method: 'PUT', body: { status: next } })
    ElMessage.success(next === 'hidden' ? '评论已隐藏' : '评论已恢复显示')
    await refresh()
  } catch (err) {
    ElMessage.error(getErrorMessage(err, '操作失败'))
  }
}

async function remove(row: any) {
  try {
    await ElMessageBox.confirm('确定删除这条评论吗？其回复也会被一并删除。', '删除确认', { type: 'warning' })
  } catch {
    return
  }
  try {
    await api(`/admin/comments/${row.id}`, { method: 'DELETE' })
    ElMessage.success('评论已删除')
    await refresh()
  } catch (err) {
    ElMessage.error(getErrorMessage(err, '删除失败'))
  }
}

useHead({ title: '评论管理 - BaldSquad 后台' })
</script>

<template>
  <div>
    <div class="admin-toolbar">
      <div>
        <h2 style="margin: 0; font-size: 19px">评论管理</h2>
        <p class="muted small" style="margin: 2px 0 0">共 {{ data?.total || 0 }} 条评论</p>
      </div>
      <div style="display: flex; gap: 10px; flex-wrap: wrap">
        <el-select v-model="status" placeholder="全部状态" clearable style="width: 130px" @change="page = 1">
          <el-option label="显示中" value="visible" />
          <el-option label="已隐藏" value="hidden" />
        </el-select>
        <el-input
          v-model="keyword"
          placeholder="搜索评论内容"
          clearable
          style="width: 220px"
          @keyup.enter="search"
          @clear="search"
        />
        <button class="btn btn-outline" @click="search">搜索</button>
      </div>
    </div>

    <div class="admin-card">
      <el-table v-loading="pending" :data="data?.items || []" style="width: 100%">
        <el-table-column prop="id" label="ID" width="70" />
        <el-table-column label="用户" width="130">
          <template #default="{ row }">
            <div style="font-weight: 600">{{ row.user?.username }}</div>
            <div class="muted small">ID: {{ row.user_id }}</div>
          </template>
        </el-table-column>
        <el-table-column prop="content" label="评论内容" min-width="240" />
        <el-table-column label="所属章节" min-width="200">
          <template #default="{ row }">
            <div>{{ row.chapter_title || '—' }}</div>
            <div class="muted small">{{ row.course_title || '' }}</div>
          </template>
        </el-table-column>
        <el-table-column label="状态" width="90">
          <template #default="{ row }">
            <el-tag :type="row.status === 'visible' ? 'success' : 'info'" size="small">
              {{ row.status === 'visible' ? '显示中' : '已隐藏' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="时间" width="170">
          <template #default="{ row }">{{ new Date(row.created_at).toLocaleString('zh-CN', { hour12: false }) }}</template>
        </el-table-column>
        <el-table-column label="操作" width="160" fixed="right">
          <template #default="{ row }">
            <el-button link type="primary" @click="toggleStatus(row)">
              {{ row.status === 'visible' ? '隐藏' : '显示' }}
            </el-button>
            <el-button link type="danger" @click="remove(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>

      <div v-if="(data?.total || 0) > pageSize" style="display: flex; justify-content: center; margin-top: 16px">
        <el-pagination
          v-model:current-page="page"
          :page-size="pageSize"
          :total="data?.total || 0"
          layout="prev, pager, next"
        />
      </div>
    </div>
  </div>
</template>
