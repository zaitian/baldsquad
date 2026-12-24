<script setup lang="ts">
import { ElMessage, ElMessageBox } from 'element-plus'

definePageMeta({
  layout: 'admin',
  middleware: 'admin'
})

const { api } = useApi()
const { user: me } = useAuth()
const keyword = ref('')
const appliedKeyword = ref('')
const page = ref(1)
const pageSize = 20

const { data, pending, refresh } = await useAsyncData(
  () => `admin-users-${page.value}-${appliedKeyword.value}`,
  () => api<any>('/admin/users', { query: { page: page.value, page_size: pageSize, keyword: appliedKeyword.value || undefined } })
)

function search() {
  const next = keyword.value.trim()
  const keyChanged = next !== appliedKeyword.value || page.value !== 1
  page.value = 1
  appliedKeyword.value = next
  if (!keyChanged) refresh()
}

const roleLabels: Record<string, string> = {
  student: '学员',
  teacher: '教师',
  assistant: '助教',
  admin: '管理员'
}

async function updateRole(row: any, nextRole: string) {
  if (!nextRole || nextRole === row.role) return
  try {
    await ElMessageBox.confirm(`确定将用户「${row.username}」的角色改为「${roleLabels[nextRole] || nextRole}」吗？`, '确认操作', { type: 'warning' })
  } catch {
    return
  }
  try {
    await api(`/admin/users/${row.id}`, { method: 'PUT', body: { role: nextRole } })
    ElMessage.success('用户角色已更新')
    await refresh()
  } catch (err) {
    ElMessage.error(getErrorMessage(err, '操作失败'))
  }
}

async function toggleStatus(row: any) {
  const nextStatus = row.status === 'active' ? 'disabled' : 'active'
  const label = nextStatus === 'disabled' ? '禁用' : '启用'
  try {
    await ElMessageBox.confirm(`确定${label}用户「${row.username}」吗？`, '确认操作', { type: 'warning' })
  } catch {
    return
  }
  try {
    await api(`/admin/users/${row.id}`, { method: 'PUT', body: { status: nextStatus } })
    ElMessage.success(nextStatus === 'disabled' ? '用户已禁用' : '用户已启用')
    await refresh()
  } catch (err) {
    ElMessage.error(getErrorMessage(err, '操作失败'))
  }
}

useHead({ title: '用户管理 - BaldSquad 后台' })
</script>

<template>
  <div>
    <div class="admin-toolbar">
      <div>
        <h2 style="margin: 0; font-size: 19px">用户管理</h2>
        <p class="muted small" style="margin: 2px 0 0">共 {{ data?.total || 0 }} 位用户</p>
      </div>
      <div style="display: flex; gap: 10px">
        <el-input
          v-model="keyword"
          placeholder="搜索用户名 / 邮箱"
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
        <el-table-column label="用户" min-width="180">
          <template #default="{ row }">
            <div style="display: flex; align-items: center; gap: 8px">
              <span class="user-avatar">{{ row.username.slice(0, 1).toUpperCase() }}</span>
              <div>
                <div style="font-weight: 600">{{ row.username }}</div>
                <div class="muted small">{{ row.email || '未填写邮箱' }}</div>
              </div>
            </div>
          </template>
        </el-table-column>
        <el-table-column label="角色" width="150">
          <template #default="{ row }">
            <el-tag v-if="row.id === me?.id" :type="row.role === 'admin' ? 'danger' : 'info'" size="small">
              {{ roleLabels[row.role] || row.role }}
            </el-tag>
            <el-select
              v-else
              :model-value="row.role"
              size="small"
              style="width: 108px"
              @change="(value: string) => updateRole(row, value)"
            >
              <el-option v-for="(label, value) in roleLabels" :key="value" :label="label" :value="value" />
            </el-select>
          </template>
        </el-table-column>
        <el-table-column label="状态" width="90">
          <template #default="{ row }">
            <el-tag :type="row.status === 'active' ? 'success' : 'info'" size="small">
              {{ row.status === 'active' ? '正常' : '已禁用' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="progress_count" label="完成章节" width="100" />
        <el-table-column prop="favorite_count" label="收藏课程" width="100" />
        <el-table-column label="注册时间" width="170">
          <template #default="{ row }">{{ new Date(row.created_at).toLocaleString('zh-CN', { hour12: false }) }}</template>
        </el-table-column>
        <el-table-column label="操作" width="200" fixed="right">
          <template #default="{ row }">
            <template v-if="row.id !== me?.id">
              <el-button link :type="row.status === 'active' ? 'danger' : 'success'" @click="toggleStatus(row)">
                {{ row.status === 'active' ? '禁用' : '启用' }}
              </el-button>
            </template>
            <span v-else class="muted small">当前登录账号</span>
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
