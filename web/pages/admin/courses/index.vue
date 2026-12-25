<script setup lang="ts">
import { ElMessage, ElMessageBox } from 'element-plus'

definePageMeta({
  layout: 'admin',
  middleware: 'admin'
})

const { api } = useApi()
const { isAdmin } = useAuth()
const { pick } = useLocale()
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

const courseActionLabels = computed<Record<string, string>>(() => ({
  publish: pick('发布', 'Published'),
  draft: pick('设为草稿', 'Set to draft'),
  delete: pick('删除', 'Delete')
}))

function courseActionMessage(action: string, count: number) {
  const en =
    action === 'publish'
      ? `Published ${count} course${count === 1 ? '' : 's'}`
      : action === 'draft'
        ? `Moved ${count} course${count === 1 ? '' : 's'} to draft`
        : `Deleted ${count} course${count === 1 ? '' : 's'}`
  return pick(`已${courseActionLabels.value[action]} ${count} 门课程`, en)
}

async function batch(action: string) {
  if (!selected.value.length) {
    ElMessage.warning(pick('请先选择要操作的课程', 'Please select courses to operate on first'))
    return
  }
  if (action === 'delete') {
    try {
      await ElMessageBox.confirm(
        pick(
          `确定删除选中的 ${selected.value.length} 门课程吗？其章节、题目、评论与学习记录也会被删除。`,
          `Delete the ${selected.value.length} selected course${selected.value.length === 1 ? '' : 's'}? Its chapters, questions, comments and learning records will also be deleted.`
        ),
        pick('批量删除确认', 'Confirm Batch Delete'),
        { type: 'warning' }
      )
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
    ElMessage.success(courseActionMessage(action, res.affected))
    await refresh()
  } catch (err) {
    ElMessage.error(getErrorMessage(err, pick('批量操作失败', 'Batch operation failed')))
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
      pick(
        `导入完成：分类 ${res.categories}、课程 ${res.courses}、章节 ${res.chapters}、题目 ${res.quizzes}${issueCount ? `，校验提示 ${issueCount} 条` : ''}`,
        `Import complete: ${res.categories} categories, ${res.courses} courses, ${res.chapters} chapters, ${res.quizzes} quizzes${issueCount ? `, ${issueCount} validation notice${issueCount === 1 ? '' : 's'}` : ''}`
      )
    )
    await refresh()
  } catch (err) {
    ElMessage.error(getErrorMessage(err, pick('导入失败', 'Import failed')))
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
    ElMessage.error(getErrorMessage(err, pick('导出失败', 'Export failed')))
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
    ElMessage.warning(pick('请填写所属分类、课程标题和 Slug', 'Please fill in the category, course title and Slug'))
    return
  }
  const cover = form.cover.trim()
  if (cover && !/^https?:\/\//.test(cover) && [...cover].length > 8) {
    ElMessage.warning(pick('封面只能填写 emoji / 短文字，或 http(s) 图片 URL', 'Cover must be an emoji / short text, or an http(s) image URL'))
    return
  }
  saving.value = true
  try {
    const payload: Record<string, any> = { ...form }
    if (isAdmin.value) payload.owner_id = form.owner_id || 0
    else delete payload.owner_id
    if (editingId.value) {
      await api(`/admin/courses/${editingId.value}`, { method: 'PUT', body: payload })
      ElMessage.success(pick('课程已更新', 'Course updated'))
    } else {
      await api('/admin/courses', { method: 'POST', body: payload })
      ElMessage.success(pick('课程已创建', 'Course created'))
    }
    dialogVisible.value = false
    await refresh()
  } catch (err) {
    ElMessage.error(getErrorMessage(err, pick('保存失败', 'Save failed')))
  } finally {
    saving.value = false
  }
}

async function remove(row: any) {
  try {
    await ElMessageBox.confirm(
      pick(
        `删除课程「${row.title}」将同时删除其章节、题目、评论和学习记录，确定继续吗？`,
        `Deleting course "${row.title}" will also delete its chapters, questions, comments and learning records. Continue?`
      ),
      pick('删除确认', 'Confirm Delete'),
      { type: 'warning' }
    )
  } catch {
    return
  }
  try {
    await api(`/admin/courses/${row.id}`, { method: 'DELETE' })
    ElMessage.success(pick('课程已删除', 'Course deleted'))
    await refresh()
  } catch (err) {
    ElMessage.error(getErrorMessage(err, pick('删除失败', 'Delete failed')))
  }
}

const levelText = computed<Record<string, string>>(() => ({
  beginner: pick('入门', 'Beginner'),
  intermediate: pick('进阶', 'Intermediate'),
  advanced: pick('高级', 'Advanced')
}))

useHead({ title: () => pick('课程管理 - BaldSquad 后台', 'Courses - BaldSquad Admin') })
</script>

<template>
  <div>
    <div class="admin-toolbar">
      <div>
        <h2 style="margin: 0; font-size: 19px">{{ pick('课程管理', 'Courses') }}</h2>
        <p class="muted small" style="margin: 2px 0 0">{{ pick(`共 ${data?.total || 0} 门课程`, `${data?.total || 0} courses`) }}</p>
      </div>
      <div style="display: flex; gap: 10px; flex-wrap: wrap">
        <input ref="importInputRef" type="file" accept=".zip,application/zip" style="display: none" @change="onImportPicked" />
        <button v-if="isAdmin" class="btn btn-outline" :disabled="importing" @click="pickImport">
          {{ importing ? pick('导入中…', 'Importing…') : pick('导入 Markdown 包', 'Import Markdown Package') }}
        </button>
        <button class="btn btn-primary" @click="openCreate">{{ pick('+ 新建课程', '+ New Course') }}</button>
      </div>
    </div>

    <div class="admin-card">
      <div class="admin-toolbar">
        <div style="display: flex; gap: 10px; flex-wrap: wrap">
          <el-select v-model="categoryId" :placeholder="pick('全部分类', 'All categories')" clearable style="width: 150px" @change="page = 1">
            <el-option v-for="cat in catData?.items || []" :key="cat.id" :label="`${cat.icon} ${cat.name}`" :value="cat.id" />
          </el-select>
          <el-select v-model="status" :placeholder="pick('全部状态', 'All statuses')" clearable style="width: 130px" @change="page = 1">
            <el-option :label="pick('已发布', 'Published')" value="published" />
            <el-option :label="pick('草稿', 'Draft')" value="draft" />
          </el-select>
          <el-input
            v-model="keyword"
            :placeholder="pick('搜索课程标题 / Slug', 'Search course title / Slug')"
            clearable
            style="width: 220px"
            @keyup.enter="search"
            @clear="search"
          />
          <button class="btn btn-outline" @click="search">{{ pick('搜索', 'Search') }}</button>
        </div>
        <div v-if="isAdmin" style="display: flex; gap: 8px; flex-wrap: wrap">
          <span class="muted small" style="align-self: center">{{ pick(`已选 ${selected.length} 项`, `${selected.length} selected`) }}</span>
          <button class="btn btn-outline btn-sm" :disabled="batching" @click="batch('publish')">{{ pick('批量发布', 'Bulk publish') }}</button>
          <button class="btn btn-outline btn-sm" :disabled="batching" @click="batch('draft')">{{ pick('批量草稿', 'Bulk draft') }}</button>
          <button class="btn btn-outline btn-sm" :disabled="batching" @click="batch('delete')">{{ pick('批量删除', 'Bulk delete') }}</button>
        </div>
      </div>

      <el-table v-loading="pending" :data="data?.items || []" style="width: 100%" @selection-change="onSelectionChange">
        <el-table-column v-if="isAdmin" type="selection" width="46" />
        <el-table-column :label="pick('课程', 'Course')" min-width="220">
          <template #default="{ row }">
            <div style="font-weight: 600">{{ row.title }}</div>
            <div class="muted small">{{ row.slug }}</div>
          </template>
        </el-table-column>
        <el-table-column :label="pick('分类', 'Category')" width="120">
          <template #default="{ row }">{{ row.category?.name }}</template>
        </el-table-column>
        <el-table-column v-if="isAdmin" :label="pick('归属教师', 'Owner')" width="120">
          <template #default="{ row }">
            <span v-if="row.owner?.username">{{ row.owner.username }}</span>
            <span v-else class="muted small">{{ pick('未分配', 'Unassigned') }}</span>
          </template>
        </el-table-column>
        <el-table-column :label="pick('难度', 'Level')" width="90">
          <template #default="{ row }">
            <span class="level-badge" :class="`level-${row.level}`">{{ levelText[row.level] || row.level }}</span>
          </template>
        </el-table-column>
        <el-table-column :label="pick('章节数', 'Chapters')" width="110">
          <template #default="{ row }">
            {{ row.chapter_count }}
            <el-tag v-if="row.pending_review_count > 0" type="warning" size="small" style="margin-left: 4px">
              {{ pick(`待审 ${row.pending_review_count}`, `${row.pending_review_count} pending`) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column :label="pick('状态', 'Status')" width="90">
          <template #default="{ row }">
            <el-tag :type="row.status === 'published' ? 'success' : 'info'" size="small">
              {{ row.status === 'published' ? pick('已发布', 'Published') : pick('草稿', 'Draft') }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="sort" :label="pick('排序', 'Sort')" width="70" />
        <el-table-column :label="pick('操作', 'Actions')" width="280" fixed="right">
          <template #default="{ row }">
            <NuxtLink :to="`/admin/courses/${row.id}`">
              <el-button link type="primary">{{ pick('章节管理', 'Manage chapters') }}</el-button>
            </NuxtLink>
            <el-button link type="primary" @click="openEdit(row)">{{ pick('编辑', 'Edit') }}</el-button>
            <el-button link type="primary" @click="exportCourse(row)">{{ pick('导出', 'Export') }}</el-button>
            <el-button link type="danger" @click="remove(row)">{{ pick('删除', 'Delete') }}</el-button>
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

    <el-dialog v-model="dialogVisible" :title="editingId ? pick('编辑课程', 'Edit Course') : pick('新建课程', 'New Course')" width="560px">
      <el-form label-width="80px">
        <el-form-item :label="pick('所属分类', 'Category')" required>
          <el-select v-model="form.category_id" :placeholder="pick('选择分类', 'Select a category')" style="width: 100%">
            <el-option v-for="cat in catData?.items || []" :key="cat.id" :label="`${cat.icon} ${cat.name}`" :value="cat.id" />
          </el-select>
        </el-form-item>
        <el-form-item v-if="isAdmin" :label="pick('归属教师', 'Owner')">
          <el-select v-model="form.owner_id" :placeholder="pick('未分配（可稍后指定）', 'Unassigned (can be set later)')" clearable style="width: 100%">
            <el-option :label="pick('未分配', 'Unassigned')" :value="0" />
            <el-option
              v-for="teacher in teacherData?.items || []"
              :key="teacher.id"
              :label="`${teacher.username}${pick(`（${teacher.role === 'admin' ? '管理员' : teacher.role === 'assistant' ? '助教' : '教师'}）`, ` (${teacher.role === 'admin' ? 'Admin' : teacher.role === 'assistant' ? 'Assistant' : 'Teacher'})`)}`"
              :value="teacher.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item :label="pick('课程标题', 'Course Title')" required>
          <el-input v-model="form.title" :placeholder="pick('例如：TypeScript 入门教程', 'e.g. TypeScript Getting Started')" />
        </el-form-item>
        <el-form-item label="Slug" required>
          <el-input v-model="form.slug" :placeholder="pick('小写字母、数字和短横线，例如 typescript', 'Lowercase letters, numbers and hyphens, e.g. typescript')" />
        </el-form-item>
        <el-form-item :label="pick('课程简介', 'Summary')">
          <el-input v-model="form.summary" type="textarea" :rows="2" />
        </el-form-item>
        <el-form-item :label="pick('封面', 'Cover')">
          <el-input v-model="form.cover" :placeholder="pick('emoji 或 https:// 图片地址（留空使用分类图标）', 'Emoji or https:// image URL (leave empty to use category icon)')" />
          <div class="cover-preview">
            <img v-if="isCoverUrl && !coverPreviewFailed" :src="form.cover" :alt="pick('封面预览', 'Cover preview')" @error="coverPreviewFailed = true" />
            <span v-else>{{ form.cover || '📘' }}</span>
          </div>
          <p class="muted small" style="margin: 4px 0 0">{{ pick('封面支持 emoji / 短文字或 http(s) 图片地址，加载失败时自动回退为分类图标', 'Cover supports an emoji / short text or an http(s) image URL; falls back to the category icon if loading fails') }}</p>
        </el-form-item>
        <el-form-item :label="pick('难度等级', 'Level')">
          <el-select v-model="form.level" style="width: 100%">
            <el-option :label="pick('入门', 'Beginner')" value="beginner" />
            <el-option :label="pick('进阶', 'Intermediate')" value="intermediate" />
            <el-option :label="pick('高级', 'Advanced')" value="advanced" />
          </el-select>
        </el-form-item>
        <el-form-item :label="pick('标签', 'Tags')">
          <el-input v-model="form.tags" :placeholder="pick('多个标签用逗号分隔，例如：JavaScript,前端', 'Separate tags with commas, e.g. JavaScript,Frontend')" />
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
