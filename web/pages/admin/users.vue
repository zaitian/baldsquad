<script setup lang="ts">
import { ElMessage, ElMessageBox } from 'element-plus'

definePageMeta({
  layout: 'admin',
  middleware: 'admin'
})

const { api } = useApi()
const { user: me } = useAuth()
const { pick } = useLocale()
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

const roleLabels = computed<Record<string, string>>(() => ({
  student: pick('学员', 'Student'),
  teacher: pick('教师', 'Teacher'),
  assistant: pick('助教', 'Assistant'),
  admin: pick('管理员', 'Admin')
}))

async function updateRole(row: any, nextRole: string) {
  if (!nextRole || nextRole === row.role) return
  const nextRoleLabel = roleLabels.value[nextRole] || nextRole
  try {
    await ElMessageBox.confirm(
      pick(
        `确定将用户「${row.username}」的角色改为「${nextRoleLabel}」吗？`,
        `Change the role of user "${row.username}" to "${nextRoleLabel}"?`
      ),
      pick('确认操作', 'Confirm action'),
      { type: 'warning' }
    )
  } catch {
    return
  }
  try {
    await api(`/admin/users/${row.id}`, { method: 'PUT', body: { role: nextRole } })
    ElMessage.success(pick('用户角色已更新', 'User role updated'))
    await refresh()
  } catch (err) {
    ElMessage.error(getErrorMessage(err, pick('操作失败', 'Operation failed')))
  }
}

async function toggleStatus(row: any) {
  const nextStatus = row.status === 'active' ? 'disabled' : 'active'
  const label = nextStatus === 'disabled' ? '禁用' : '启用'
  const labelEn = nextStatus === 'disabled' ? 'disable' : 'enable'
  try {
    await ElMessageBox.confirm(
      pick(`确定${label}用户「${row.username}」吗？`, `Are you sure you want to ${labelEn} user "${row.username}"?`),
      pick('确认操作', 'Confirm action'),
      { type: 'warning' }
    )
  } catch {
    return
  }
  try {
    await api(`/admin/users/${row.id}`, { method: 'PUT', body: { status: nextStatus } })
    ElMessage.success(
      nextStatus === 'disabled'
        ? pick('用户已禁用', 'User disabled')
        : pick('用户已启用', 'User enabled')
    )
    await refresh()
  } catch (err) {
    ElMessage.error(getErrorMessage(err, pick('操作失败', 'Operation failed')))
  }
}

useHead({ title: () => pick('用户管理 - BaldSquad 后台', 'Users - BaldSquad Admin') })
</script>

<template>
  <div>
    <div class="admin-toolbar">
      <div>
        <h2 style="margin: 0; font-size: 19px">{{ pick('用户管理', 'Users') }}</h2>
        <p class="muted small" style="margin: 2px 0 0">
          {{ pick(`共 ${data?.total || 0} 位用户`, `${data?.total || 0} users`) }}
        </p>
      </div>
      <div style="display: flex; gap: 10px">
        <el-input
          v-model="keyword"
          :placeholder="pick('搜索用户名 / 邮箱', 'Search username / email')"
          clearable
          style="width: 220px"
          @keyup.enter="search"
          @clear="search"
        />
        <button class="btn btn-outline" @click="search">{{ pick('搜索', 'Search') }}</button>
      </div>
    </div>

    <div class="admin-card">
      <el-table v-loading="pending" :data="data?.items || []" style="width: 100%">
        <el-table-column prop="id" label="ID" width="70" />
        <el-table-column :label="pick('用户', 'User')" min-width="180">
          <template #default="{ row }">
            <div style="display: flex; align-items: center; gap: 8px">
              <span class="user-avatar">{{ row.username.slice(0, 1).toUpperCase() }}</span>
              <div>
                <div style="font-weight: 600">{{ row.username }}</div>
                <div class="muted small">{{ row.email || pick('未填写邮箱', 'No email') }}</div>
              </div>
            </div>
          </template>
        </el-table-column>
        <el-table-column :label="pick('角色', 'Role')" width="150">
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
        <el-table-column :label="pick('状态', 'Status')" width="90">
          <template #default="{ row }">
            <el-tag :type="row.status === 'active' ? 'success' : 'info'" size="small">
              {{ row.status === 'active' ? pick('正常', 'Active') : pick('已禁用', 'Disabled') }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="progress_count" :label="pick('完成章节', 'Chapters done')" width="100" />
        <el-table-column prop="favorite_count" :label="pick('收藏课程', 'Saved courses')" width="100" />
        <el-table-column :label="pick('注册时间', 'Registered')" width="170">
          <template #default="{ row }">{{ new Date(row.created_at).toLocaleString('zh-CN', { hour12: false }) }}</template>
        </el-table-column>
        <el-table-column :label="pick('操作', 'Actions')" width="200" fixed="right">
          <template #default="{ row }">
            <template v-if="row.id !== me?.id">
              <el-button link :type="row.status === 'active' ? 'danger' : 'success'" @click="toggleStatus(row)">
                {{ row.status === 'active' ? pick('禁用', 'Disable') : pick('启用', 'Enable') }}
              </el-button>
            </template>
            <span v-else class="muted small">{{ pick('当前登录账号', 'Current account') }}</span>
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
