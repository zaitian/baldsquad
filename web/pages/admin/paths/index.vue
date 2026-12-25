<script setup lang="ts">
import { ElMessage, ElMessageBox } from 'element-plus'

definePageMeta({
  layout: 'admin',
  middleware: 'admin'
})

const { api } = useApi()
const { pick } = useLocale()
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
    ElMessage.warning(pick('请填写路径标题和 Slug', 'Please fill in the path title and Slug'))
    return
  }
  saving.value = true
  try {
    if (editingId.value) {
      await api(`/admin/paths/${editingId.value}`, { method: 'PUT', body: { ...form } })
      ElMessage.success(pick('学习路径已更新', 'Learning path updated'))
    } else {
      await api('/admin/paths', { method: 'POST', body: { ...form } })
      ElMessage.success(pick('学习路径已创建', 'Learning path created'))
    }
    dialogVisible.value = false
    await refresh()
  } catch (err) {
    ElMessage.error(getErrorMessage(err, pick('保存失败', 'Failed to save')))
  } finally {
    saving.value = false
  }
}

async function remove(row: any) {
  try {
    await ElMessageBox.confirm(
      pick(
        `确定删除学习路径「${row.title}」吗？路径与课程的关联也会被移除。`,
        `Are you sure you want to delete learning path "${row.title}"? Its course associations will also be removed.`
      ),
      pick('删除确认', 'Confirm Deletion'),
      { type: 'warning' }
    )
  } catch {
    return
  }
  try {
    await api(`/admin/paths/${row.id}`, { method: 'DELETE' })
    ElMessage.success(pick('学习路径已删除', 'Learning path deleted'))
    await refresh()
  } catch (err) {
    ElMessage.error(getErrorMessage(err, pick('删除失败', 'Failed to delete')))
  }
}

const levelText = computed<Record<string, string>>(() => ({
  beginner: pick('入门', 'Beginner'),
  intermediate: pick('进阶', 'Intermediate'),
  advanced: pick('高级', 'Advanced')
}))

useHead({ title: () => pick('学习路径管理 - BaldSquad 后台', 'Learning Path Management - BaldSquad Admin') })
</script>

<template>
  <div>
    <div class="admin-toolbar">
      <div>
        <h2 style="margin: 0; font-size: 19px">{{ pick('学习路径', 'Learning Paths') }}</h2>
        <p class="muted small" style="margin: 2px 0 0">{{ pick('把多门课程按顺序串联成学习路径，帮助学员循序渐进学习', 'Chain multiple courses into an ordered learning path so learners can progress step by step') }}</p>
      </div>
      <button class="btn btn-primary" @click="openCreate">{{ pick('+ 新建路径', '+ New Path') }}</button>
    </div>

    <div class="admin-card">
      <el-table v-loading="pending" :data="data?.items || []" style="width: 100%" :empty-text="pick('暂无学习路径', 'No learning paths yet')">
        <el-table-column :label="pick('路径', 'Path')" min-width="220">
          <template #default="{ row }">
            <div style="font-weight: 600">{{ row.cover }} {{ row.title }}</div>
            <div class="muted small">{{ row.slug }} · {{ row.summary }}</div>
          </template>
        </el-table-column>
        <el-table-column :label="pick('难度', 'Level')" width="90">
          <template #default="{ row }">
            <span class="level-badge" :class="`level-${row.level}`">{{ levelText[row.level] || row.level }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="course_count" :label="pick('课程数', 'Courses')" width="90" />
        <el-table-column :label="pick('状态', 'Status')" width="90">
          <template #default="{ row }">
            <el-tag :type="row.status === 'published' ? 'success' : 'info'" size="small">
              {{ row.status === 'published' ? pick('已发布', 'Published') : pick('草稿', 'Draft') }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="sort" :label="pick('排序', 'Sort')" width="70" />
        <el-table-column :label="pick('操作', 'Actions')" width="250" fixed="right">
          <template #default="{ row }">
            <NuxtLink :to="`/admin/paths/${row.id}`">
              <el-button link type="primary">{{ pick('课程编排', 'Course Ordering') }}</el-button>
            </NuxtLink>
            <el-button link type="primary" @click="openEdit(row)">{{ pick('编辑', 'Edit') }}</el-button>
            <el-button link type="danger" @click="remove(row)">{{ pick('删除', 'Delete') }}</el-button>
          </template>
        </el-table-column>
      </el-table>
    </div>

    <el-dialog v-model="dialogVisible" :title="editingId ? pick('编辑学习路径', 'Edit Learning Path') : pick('新建学习路径', 'New Learning Path')" width="560px">
      <el-form label-width="80px">
        <el-form-item :label="pick('路径标题', 'Path Title')" required>
          <el-input v-model="form.title" :placeholder="pick('例如：前端工程师入门', 'e.g. Getting Started as a Frontend Engineer')" />
        </el-form-item>
        <el-form-item label="Slug" required>
          <el-input v-model="form.slug" :placeholder="pick('小写字母、数字和短横线，例如 frontend-engineer', 'Lowercase letters, numbers and hyphens, e.g. frontend-engineer')" />
        </el-form-item>
        <el-form-item :label="pick('路径简介', 'Path Summary')">
          <el-input v-model="form.summary" type="textarea" :rows="3" :placeholder="pick('描述这条路径适合谁、学完能掌握什么', 'Describe who this path is for and what learners will master')" />
        </el-form-item>
        <el-form-item :label="pick('封面', 'Cover')">
          <el-input v-model="form.cover" :placeholder="pick('emoji 或 https:// 图片地址', 'An emoji or https:// image URL')" />
        </el-form-item>
        <el-form-item :label="pick('难度', 'Level')">
          <el-select v-model="form.level" style="width: 100%">
            <el-option :label="pick('入门', 'Beginner')" value="beginner" />
            <el-option :label="pick('进阶', 'Intermediate')" value="intermediate" />
            <el-option :label="pick('高级', 'Advanced')" value="advanced" />
          </el-select>
        </el-form-item>
        <el-form-item :label="pick('排序', 'Sort')">
          <el-input-number v-model="form.sort" :min="0" />
        </el-form-item>
        <el-form-item :label="pick('状态', 'Status')">
          <el-select v-model="form.status" style="width: 100%">
            <el-option :label="pick('已发布', 'Published')" value="published" />
            <el-option :label="pick('草稿', 'Draft')" value="draft" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">{{ pick('取消', 'Cancel') }}</el-button>
        <el-button type="primary" :loading="saving" @click="save">{{ pick('保存', 'Save') }}</el-button>
      </template>
    </el-dialog>
  </div>
</template>
