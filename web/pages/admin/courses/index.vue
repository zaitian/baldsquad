<script setup lang="ts">
import { ElMessage, ElMessageBox } from 'element-plus'

definePageMeta({
  layout: 'admin',
  middleware: 'admin'
})

const { api } = useApi()
const { isAdmin } = useAuth()
const keyword = ref('')
const appliedKeyword = ref('')
const status = ref('')
const categoryId = ref<number | undefined>(undefined)
const page = ref(1)
const pageSize = 20
const selected = ref<any[]>([])
const batching = ref(false)
const importing = ref(false)
const importInputRef = ref<HTMLInputElement | null>(null)

const { data: catData } = await useAsyncData('admin-categories-options', () => api<any>('/admin/categories'))
const { data: teacherData } = await useAsyncData('admin-teachers-options', () =>
  isAdmin.value ? api<any>('/admin/teachers') : Promise.resolve({ items: [] })
)

const { data, pending, refresh } = await useAsyncData(
  () => `admin-courses-${page.value}-${appliedKeyword.value}-${status.value}-${categoryId.value || 0}`,
  () =>
    api<any>('/admin/courses', {
      query: {
        page: page.value,
        page_size: pageSize,
        keyword: appliedKeyword.value || undefined,
        status: status.value || undefined,
        category_id: categoryId.value || undefined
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

function onSelectionChange(rows: any[]) {
  selected.value = rows
}

const courseActionLabels: Record<string, string> = { publish: '发布', draft: '设为草稿', delete: '删除' }

async function batch(action: string) {
  if (!selected.value.length) {
    ElMessage.warning('请先选择要操作的课程')
    return
  }
  if (action === 'delete') {
    try {
      await ElMessageBox.confirm(`确定删除选中的 ${selected.value.length} 门课程吗？其章节、题目、评论与学习记录也会被删除。`, '批量删除确认', { type: 'warning' })
    } catch {
      return
    }
  }
  batching.value = true
  try {
    const res = await api<any>('/admin/batch/courses', {
      method: 'POST',
      body: { ids: selected.value.map((row) => row.id), action }
    })
    ElMessage.success(`已${courseActionLabels[action]} ${res.affected} 门课程`)
    await refresh()
  } catch (err) {
    ElMessage.error(getErrorMessage(err, '批量操作失败'))
  } finally {
    batching.value = false
  }
}

function pickImport() {
  importInputRef.value?.click()
}

async function onImportPicked(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) return
  importing.value = true
  try {
    const formData = new FormData()
    formData.append('file', file)
    const res = await api<any>('/admin/import-content', { method: 'POST', body: formData })
    const issueCount = res.issues?.length || 0
    ElMessage.success(
      `导入完成：分类 ${res.categories}、课程 ${res.courses}、章节 ${res.chapters}、题目 ${res.quizzes}${issueCount ? `，校验提示 ${issueCount} 条` : ''}`
    )
    await refresh()
  } catch (err) {
    ElMessage.error(getErrorMessage(err, '导入失败'))
  } finally {
    importing.value = false
    input.value = ''
  }
}

async function exportCourse(row: any) {
  try {
    const blob = await api<any>(`/admin/courses/${row.id}/export`, { responseType: 'blob' })
    const url = URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = `${row.slug}.zip`
    link.click()
    URL.revokeObjectURL(url)
  } catch (err) {
    ElMessage.error(getErrorMessage(err, '导出失败'))
  }
}

const dialogVisible = ref(false)
const saving = ref(false)
const editingId = ref<number | null>(null)
const coverPreviewFailed = ref(false)
const form = reactive({
  category_id: 0,
  owner_id: 0,
  title: '',
  slug: '',
  summary: '',
  cover: '',
  level: 'beginner',
  tags: '',
  sort: 0,
  status: 'published'
})

const isCoverUrl = computed(() => /^https?:\/\//.test(form.cover.trim()))
watch(() => form.cover, () => {
  coverPreviewFailed.value = false
})

function openCreate() {
  editingId.value = null
  Object.assign(form, {
    category_id: catData.value?.items?.[0]?.id || 0,
    owner_id: 0,
    title: '',
    slug: '',
    summary: '',
    cover: '',
    level: 'beginner',
    tags: '',
    sort: 0,
    status: 'published'
  })
  dialogVisible.value = true
}

function openEdit(row: any) {
  editingId.value = row.id
  Object.assign(form, {
    category_id: row.category?.id || 0,
    owner_id: row.owner_id || 0,
    title: row.title,
    slug: row.slug,
    summary: row.summary,
    cover: row.cover,
    level: row.level,
    tags: (row.tags || []).join(','),
    sort: row.sort,
    status: row.status
  })
  dialogVisible.value = true
}

async function save() {
  if (!form.category_id || !form.title.trim() || !form.slug.trim()) {
    ElMessage.warning('请填写所属分类、课程标题和 Slug')
    return
  }
  const cover = form.cover.trim()
  if (cover && !/^https?:\/\//.test(cover) && [...cover].length > 8) {
    ElMessage.warning('封面只能填写 emoji / 短文字，或 http(s) 图片 URL')
    return
  }
  saving.value = true
  try {
    const payload: Record<string, any> = { ...form }
    if (isAdmin.value) payload.owner_id = form.owner_id || 0
    else delete payload.owner_id
    if (editingId.value) {
      await api(`/admin/courses/${editingId.value}`, { method: 'PUT', body: payload })
      ElMessage.success('课程已更新')
    } else {
      await api('/admin/courses', { method: 'POST', body: payload })
      ElMessage.success('课程已创建')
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
    await ElMessageBox.confirm(`删除课程「${row.title}」将同时删除其章节、题目、评论和学习记录，确定继续吗？`, '删除确认', { type: 'warning' })
  } catch {
    return
  }
  try {
    await api(`/admin/courses/${row.id}`, { method: 'DELETE' })
    ElMessage.success('课程已删除')
    await refresh()
  } catch (err) {
    ElMessage.error(getErrorMessage(err, '删除失败'))
  }
}

const levelText: Record<string, string> = { beginner: '入门', intermediate: '进阶', advanced: '高级' }

useHead({ title: '课程管理 - BaldSquad 后台' })
</script>

<template>
  <div>
    <div class="admin-toolbar">
      <div>
        <h2 style="margin: 0; font-size: 19px">课程管理</h2>
        <p class="muted small" style="margin: 2px 0 0">共 {{ data?.total || 0 }} 门课程</p>
      </div>
      <div style="display: flex; gap: 10px; flex-wrap: wrap">
        <input ref="importInputRef" type="file" accept=".zip,application/zip" style="display: none" @change="onImportPicked" />
        <button v-if="isAdmin" class="btn btn-outline" :disabled="importing" @click="pickImport">
          {{ importing ? '导入中…' : '导入 Markdown 包' }}
        </button>
        <button class="btn btn-primary" @click="openCreate">+ 新建课程</button>
      </div>
    </div>

    <div class="admin-card">
      <div class="admin-toolbar">
        <div style="display: flex; gap: 10px; flex-wrap: wrap">
          <el-select v-model="categoryId" placeholder="全部分类" clearable style="width: 150px" @change="page = 1">
            <el-option v-for="cat in catData?.items || []" :key="cat.id" :label="`${cat.icon} ${cat.name}`" :value="cat.id" />
          </el-select>
          <el-select v-model="status" placeholder="全部状态" clearable style="width: 130px" @change="page = 1">
            <el-option label="已发布" value="published" />
            <el-option label="草稿" value="draft" />
          </el-select>
          <el-input
            v-model="keyword"
            placeholder="搜索课程标题 / Slug"
            clearable
            style="width: 220px"
            @keyup.enter="search"
            @clear="search"
          />
          <button class="btn btn-outline" @click="search">搜索</button>
        </div>
        <div v-if="isAdmin" style="display: flex; gap: 8px; flex-wrap: wrap">
          <span class="muted small" style="align-self: center">已选 {{ selected.length }} 项</span>
          <button class="btn btn-outline btn-sm" :disabled="batching" @click="batch('publish')">批量发布</button>
          <button class="btn btn-outline btn-sm" :disabled="batching" @click="batch('draft')">批量草稿</button>
          <button class="btn btn-outline btn-sm" :disabled="batching" @click="batch('delete')">批量删除</button>
        </div>
      </div>

      <el-table v-loading="pending" :data="data?.items || []" style="width: 100%" @selection-change="onSelectionChange">
        <el-table-column v-if="isAdmin" type="selection" width="46" />
        <el-table-column label="课程" min-width="220">
          <template #default="{ row }">
            <div style="font-weight: 600">{{ row.title }}</div>
            <div class="muted small">{{ row.slug }}</div>
          </template>
        </el-table-column>
        <el-table-column label="分类" width="120">
          <template #default="{ row }">{{ row.category?.name }}</template>
        </el-table-column>
        <el-table-column v-if="isAdmin" label="归属教师" width="120">
          <template #default="{ row }">
            <span v-if="row.owner?.username">{{ row.owner.username }}</span>
            <span v-else class="muted small">未分配</span>
          </template>
        </el-table-column>
        <el-table-column label="难度" width="90">
          <template #default="{ row }">
            <span class="level-badge" :class="`level-${row.level}`">{{ levelText[row.level] || row.level }}</span>
          </template>
        </el-table-column>
        <el-table-column label="章节数" width="110">
          <template #default="{ row }">
            {{ row.chapter_count }}
            <el-tag v-if="row.pending_review_count > 0" type="warning" size="small" style="margin-left: 4px">
              待审 {{ row.pending_review_count }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="状态" width="90">
          <template #default="{ row }">
            <el-tag :type="row.status === 'published' ? 'success' : 'info'" size="small">
              {{ row.status === 'published' ? '已发布' : '草稿' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="sort" label="排序" width="70" />
        <el-table-column label="操作" width="280" fixed="right">
          <template #default="{ row }">
            <NuxtLink :to="`/admin/courses/${row.id}`">
              <el-button link type="primary">章节管理</el-button>
            </NuxtLink>
            <el-button link type="primary" @click="openEdit(row)">编辑</el-button>
            <el-button link type="primary" @click="exportCourse(row)">导出</el-button>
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

    <el-dialog v-model="dialogVisible" :title="editingId ? '编辑课程' : '新建课程'" width="560px">
      <el-form label-width="80px">
        <el-form-item label="所属分类" required>
          <el-select v-model="form.category_id" placeholder="选择分类" style="width: 100%">
            <el-option v-for="cat in catData?.items || []" :key="cat.id" :label="`${cat.icon} ${cat.name}`" :value="cat.id" />
          </el-select>
        </el-form-item>
        <el-form-item v-if="isAdmin" label="归属教师">
          <el-select v-model="form.owner_id" placeholder="未分配（可稍后指定）" clearable style="width: 100%">
            <el-option label="未分配" :value="0" />
            <el-option
              v-for="teacher in teacherData?.items || []"
              :key="teacher.id"
              :label="`${teacher.username}（${teacher.role === 'admin' ? '管理员' : teacher.role === 'assistant' ? '助教' : '教师'}）`"
              :value="teacher.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="课程标题" required>
          <el-input v-model="form.title" placeholder="例如：TypeScript 入门教程" />
        </el-form-item>
        <el-form-item label="Slug" required>
          <el-input v-model="form.slug" placeholder="小写字母、数字和短横线，例如 typescript" />
        </el-form-item>
        <el-form-item label="课程简介">
          <el-input v-model="form.summary" type="textarea" :rows="2" />
        </el-form-item>
        <el-form-item label="封面">
          <el-input v-model="form.cover" placeholder="emoji 或 https:// 图片地址（留空使用分类图标）" />
          <div class="cover-preview">
            <img v-if="isCoverUrl && !coverPreviewFailed" :src="form.cover" alt="封面预览" @error="coverPreviewFailed = true" />
            <span v-else>{{ form.cover || '📘' }}</span>
          </div>
          <p class="muted small" style="margin: 4px 0 0">封面支持 emoji / 短文字或 http(s) 图片地址，加载失败时自动回退为分类图标</p>
        </el-form-item>
        <el-form-item label="难度等级">
          <el-select v-model="form.level" style="width: 100%">
            <el-option label="入门" value="beginner" />
            <el-option label="进阶" value="intermediate" />
            <el-option label="高级" value="advanced" />
          </el-select>
        </el-form-item>
        <el-form-item label="标签">
          <el-input v-model="form.tags" placeholder="多个标签用逗号分隔，例如：JavaScript,前端" />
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
