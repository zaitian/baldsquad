<script setup lang="ts">
import { ElMessage, ElMessageBox } from 'element-plus'

definePageMeta({
  layout: 'admin',
  middleware: 'admin'
})

const { api } = useApi()
const { data, pending, refresh } = await useAsyncData('admin-paths', () => api<any>('/admin/paths'))

const dialogVisible = ref(false)
const saving = ref(false)
const editingId = ref<number | null>(null)
const form = reactive({
  title: '',
  slug: '',
  summary: '',
  cover: '🧭',
  level: 'beginner',
  status: 'published',
  sort: 0
})

function openCreate() {
  editingId.value = null
  Object.assign(form, { title: '', slug: '', summary: '', cover: '🧭', level: 'beginner', status: 'published', sort: 0 })
  dialogVisible.value = true
}

function openEdit(row: any) {
  editingId.value = row.id
  Object.assign(form, {
    title: row.title,
    slug: row.slug,
    summary: row.summary,
    cover: row.cover,
    level: row.level,
    status: row.status,
    sort: row.sort
  })
  dialogVisible.value = true
}

async function save() {
  if (!form.title.trim() || !form.slug.trim()) {
    ElMessage.warning('请填写路径标题和 Slug')
    return
  }
  saving.value = true
  try {
    if (editingId.value) {
      await api(`/admin/paths/${editingId.value}`, { method: 'PUT', body: { ...form } })
      ElMessage.success('学习路径已更新')
    } else {
      await api('/admin/paths', { method: 'POST', body: { ...form } })
      ElMessage.success('学习路径已创建')
    }
    dialogVisible.value = false
    await refresh()
  } catch (err) {
    ElMessage.error(getErrorMessage(err, '保存失败'))
  } finally {
    saving.value = false
  }
}

async function remove(row: any) {
  try {
    await ElMessageBox.confirm(`确定删除学习路径「${row.title}」吗？路径与课程的关联也会被移除。`, '删除确认', { type: 'warning' })
  } catch {
    return
  }
  try {
    await api(`/admin/paths/${row.id}`, { method: 'DELETE' })
    ElMessage.success('学习路径已删除')
    await refresh()
  } catch (err) {
    ElMessage.error(getErrorMessage(err, '删除失败'))
  }
}

const levelText: Record<string, string> = { beginner: '入门', intermediate: '进阶', advanced: '高级' }

useHead({ title: '学习路径管理 - BaldSquad 后台' })
</script>

<template>
  <div>
    <div class="admin-toolbar">
      <div>
        <h2 style="margin: 0; font-size: 19px">学习路径</h2>
        <p class="muted small" style="margin: 2px 0 0">把多门课程按顺序串联成学习路径，帮助学员循序渐进学习</p>
      </div>
      <button class="btn btn-primary" @click="openCreate">+ 新建路径</button>
    </div>

    <div class="admin-card">
      <el-table v-loading="pending" :data="data?.items || []" style="width: 100%" empty-text="暂无学习路径">
        <el-table-column label="路径" min-width="220">
          <template #default="{ row }">
            <div style="font-weight: 600">{{ row.cover }} {{ row.title }}</div>
            <div class="muted small">{{ row.slug }} · {{ row.summary }}</div>
          </template>
        </el-table-column>
        <el-table-column label="难度" width="90">
          <template #default="{ row }">
            <span class="level-badge" :class="`level-${row.level}`">{{ levelText[row.level] || row.level }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="course_count" label="课程数" width="90" />
        <el-table-column label="状态" width="90">
          <template #default="{ row }">
            <el-tag :type="row.status === 'published' ? 'success' : 'info'" size="small">
              {{ row.status === 'published' ? '已发布' : '草稿' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="sort" label="排序" width="70" />
        <el-table-column label="操作" width="250" fixed="right">
          <template #default="{ row }">
            <NuxtLink :to="`/admin/paths/${row.id}`">
              <el-button link type="primary">课程编排</el-button>
            </NuxtLink>
            <el-button link type="primary" @click="openEdit(row)">编辑</el-button>
            <el-button link type="danger" @click="remove(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </div>

    <el-dialog v-model="dialogVisible" :title="editingId ? '编辑学习路径' : '新建学习路径'" width="560px">
      <el-form label-width="80px">
        <el-form-item label="路径标题" required>
          <el-input v-model="form.title" placeholder="例如：前端工程师入门" />
        </el-form-item>
        <el-form-item label="Slug" required>
          <el-input v-model="form.slug" placeholder="小写字母、数字和短横线，例如 frontend-engineer" />
        </el-form-item>
        <el-form-item label="路径简介">
          <el-input v-model="form.summary" type="textarea" :rows="3" placeholder="描述这条路径适合谁、学完能掌握什么" />
        </el-form-item>
        <el-form-item label="封面">
          <el-input v-model="form.cover" placeholder="emoji 或 https:// 图片地址" />
        </el-form-item>
        <el-form-item label="难度">
          <el-select v-model="form.level" style="width: 100%">
            <el-option label="入门" value="beginner" />
            <el-option label="进阶" value="intermediate" />
            <el-option label="高级" value="advanced" />
          </el-select>
        </el-form-item>
        <el-form-item label="排序">
          <el-input-number v-model="form.sort" :min="0" />
        </el-form-item>
        <el-form-item label="状态">
          <el-select v-model="form.status" style="width: 100%">
            <el-option label="已发布" value="published" />
            <el-option label="草稿" value="draft" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="save">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>
