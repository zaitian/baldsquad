<script setup lang="ts">
import { ElMessage, ElMessageBox } from 'element-plus'

definePageMeta({
  layout: 'admin',
  middleware: 'admin'
})

const route = useRoute()
const courseId = computed(() => String(route.params.id))
const { api } = useApi()
const { isAdmin } = useAuth()
const { pick } = useLocale()
const keyword = ref('')
const appliedKeyword = ref('')
const status = ref('')
const selected = ref<any[]>([])
const batching = ref(false)

const { data, pending, refresh } = await useAsyncData(
  () => `admin-course-chapters-${courseId.value}-${status.value}-${appliedKeyword.value}`,
  () =>
    api<any>(`/admin/courses/${courseId.value}/chapters`, {
      query: { status: status.value || undefined, keyword: appliedKeyword.value || undefined }
    })
)

function search() {
  appliedKeyword.value = keyword.value.trim()
}

function onSelectionChange(rows: any[]) {
  selected.value = rows
}

const actionLabels = computed<Record<string, string>>(() => ({
  publish: pick('发布', 'Published'),
  review: pick('设为审核中', 'Set to review'),
  draft: pick('设为草稿', 'Set to draft'),
  delete: pick('删除', 'Delete')
}))

function actionMessage(action: string, count: number) {
  const en =
    action === 'publish'
      ? `Published ${count} chapter${count === 1 ? '' : 's'}`
      : action === 'review'
        ? `Submitted ${count} chapter${count === 1 ? '' : 's'} for review`
        : action === 'draft'
          ? `Moved ${count} chapter${count === 1 ? '' : 's'} to draft`
          : `Deleted ${count} chapter${count === 1 ? '' : 's'}`
  return pick(`已${actionLabels.value[action]} ${count} 个章节`, en)
}

async function batch(action: string) {
  if (!selected.value.length) {
    ElMessage.warning(pick('请先选择要操作的章节', 'Please select chapters to operate on first'))
    return
  }
  if (action === 'delete') {
    try {
      await ElMessageBox.confirm(
        pick(
          `确定删除选中的 ${selected.value.length} 个章节吗？其题目、评论与学习记录也会被删除。`,
          `Delete the ${selected.value.length} selected chapter${selected.value.length === 1 ? '' : 's'}? Its questions, comments and learning records will also be deleted.`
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
    const res = await api<any>('/admin/batch/chapters', {
      method: 'POST',
      body: { ids: selected.value.map((row) => row.id), action }
    })
    ElMessage.success(actionMessage(action, res.affected))
    await refresh()
  } catch (err) {
    ElMessage.error(getErrorMessage(err, pick('批量操作失败', 'Batch operation failed')))
  } finally {
    batching.value = false
  }
}

async function exportCourse() {
  try {
    const blob = await api<any>(`/admin/courses/${courseId.value}/export`, { responseType: 'blob' })
    const url = URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = `${data.value?.course?.slug || 'course'}.zip`
    link.click()
    URL.revokeObjectURL(url)
  } catch (err) {
    ElMessage.error(getErrorMessage(err, pick('导出课程失败', 'Failed to export course')))
  }
}

const statusText = computed<Record<string, string>>(() => ({ published: pick('已发布', 'Published'), review: pick('审核中', 'In Review'), draft: pick('草稿', 'Draft') }))
const statusTagType: Record<string, 'success' | 'warning' | 'info'> = { published: 'success', review: 'warning', draft: 'info' }

const dialogVisible = ref(false)
const saving = ref(false)
const defaultChapterStatus = isAdmin.value ? 'published' : 'draft'
const form = reactive({ title: '', slug: '', summary: '', sort: 0, status: defaultChapterStatus })

function openCreate() {
  Object.assign(form, { title: '', slug: '', summary: '', sort: 0, status: defaultChapterStatus })
  dialogVisible.value = true
}

async function save() {
  if (!form.title.trim() || !form.slug.trim()) {
    ElMessage.warning(pick('请填写章节标题和 Slug', 'Please fill in the chapter title and Slug'))
    return
  }
  saving.value = true
  try {
    const res = await api<any>(`/admin/courses/${courseId.value}/chapters`, {
      method: 'POST',
      body: { ...form, content: `# ${form.title}\n\n在这里编写章节内容…\n` }
    })
    ElMessage.success(pick('章节已创建，正在打开编辑器', 'Chapter created, opening the editor'))
    dialogVisible.value = false
    await navigateTo(`/admin/chapters/${res.chapter.id}`)
  } catch (err) {
    ElMessage.error(getErrorMessage(err, pick('创建章节失败', 'Failed to create chapter')))
  } finally {
    saving.value = false
  }
}

async function remove(row: any) {
  try {
    await ElMessageBox.confirm(
      pick(
        `确定删除章节「${row.title}」吗？其题目、评论和学习记录也会被删除。`,
        `Delete chapter "${row.title}"? Its questions, comments and learning records will also be deleted.`
      ),
      pick('删除确认', 'Confirm Delete'),
      { type: 'warning' }
    )
  } catch {
    return
  }
  try {
    await api(`/admin/chapters/${row.id}`, { method: 'DELETE' })
    ElMessage.success(pick('章节已删除', 'Chapter deleted'))
    await refresh()
  } catch (err) {
    ElMessage.error(getErrorMessage(err, pick('删除失败', 'Delete failed')))
  }
}

useHead({
  title: () => pick(`${data.value?.course?.title || '课程'} - 章节管理 - BaldSquad 后台`, `${data.value?.course?.title || 'Course'} - Chapter Management - BaldSquad Admin`)
})
</script>

<template>
  <div>
    <div class="admin-toolbar">
      <div>
        <div class="breadcrumb" style="margin-bottom: 6px">
          <NuxtLink to="/admin/courses">{{ pick('课程管理', 'Courses') }}</NuxtLink>
          <span>/</span>
          <span>{{ data?.course?.title || pick('章节管理', 'Chapter Management') }}</span>
        </div>
        <h2 style="margin: 0; font-size: 19px">{{ data?.course?.title }} · {{ pick('章节列表', 'Chapters') }}</h2>
        <p class="muted small" style="margin: 2px 0 0">{{ pick(`共 ${data?.items?.length || 0} 个章节`, `${data?.items?.length || 0} chapters`) }}</p>
      </div>
      <div style="display: flex; gap: 10px; flex-wrap: wrap">
        <NuxtLink v-if="data?.course?.slug" :to="`/course/${data.course.slug}`" target="_blank" class="btn btn-outline">
          {{ pick('前台查看课程 ↗', 'View Course ↗') }}
        </NuxtLink>
        <button class="btn btn-outline" @click="exportCourse">{{ pick('导出课程 zip', 'Export Course zip') }}</button>
        <button class="btn btn-primary" @click="openCreate">{{ pick('+ 新建章节', '+ New Chapter') }}</button>
      </div>
    </div>

    <div class="admin-card">
      <div class="admin-toolbar">
        <div style="display: flex; gap: 10px; flex-wrap: wrap">
          <el-select v-model="status" :placeholder="pick('全部状态', 'All statuses')" clearable style="width: 130px" @change="search">
            <el-option :label="pick('已发布', 'Published')" value="published" />
            <el-option :label="pick('审核中', 'In Review')" value="review" />
            <el-option :label="pick('草稿', 'Draft')" value="draft" />
          </el-select>
          <el-input
            v-model="keyword"
            :placeholder="pick('搜索章节标题 / Slug', 'Search chapter title / Slug')"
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
          <button class="btn btn-outline btn-sm" :disabled="batching" @click="batch('review')">{{ pick('批量审核中', 'Bulk review') }}</button>
          <button class="btn btn-outline btn-sm" :disabled="batching" @click="batch('draft')">{{ pick('批量草稿', 'Bulk draft') }}</button>
          <button class="btn btn-outline btn-sm" :disabled="batching" @click="batch('delete')">{{ pick('批量删除', 'Bulk delete') }}</button>
        </div>
      </div>

      <el-table v-loading="pending" :data="data?.items || []" style="width: 100%" @selection-change="onSelectionChange">
        <el-table-column v-if="isAdmin" type="selection" width="46" />
        <el-table-column prop="sort" :label="pick('排序', 'Sort')" width="70" />
        <el-table-column :label="pick('章节', 'Chapter')" min-width="240">
          <template #default="{ row }">
            <div style="font-weight: 600">{{ row.title }}</div>
            <div class="muted small">{{ row.slug }}<span v-if="row.source_path"> · {{ pick('来源：', 'Source: ') }}{{ row.source_path }}</span></div>
          </template>
        </el-table-column>
        <el-table-column :label="pick('状态', 'Status')" width="90">
          <template #default="{ row }">
            <el-tag :type="statusTagType[row.status] || 'info'" size="small">
              {{ statusText[row.status] || row.status }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="quiz_count" :label="pick('题目数', 'Questions')" width="90" />
        <el-table-column :label="pick('更新时间', 'Updated')" width="170">
          <template #default="{ row }">{{ new Date(row.updated_at).toLocaleString('zh-CN', { hour12: false }) }}</template>
        </el-table-column>
        <el-table-column :label="pick('操作', 'Actions')" width="190" fixed="right">
          <template #default="{ row }">
            <NuxtLink :to="`/admin/chapters/${row.id}`">
              <el-button link type="primary">{{ pick('编辑内容', 'Edit Content') }}</el-button>
            </NuxtLink>
            <el-button link type="danger" @click="remove(row)">{{ pick('删除', 'Delete') }}</el-button>
          </template>
        </el-table-column>
      </el-table>
    </div>

    <el-dialog v-model="dialogVisible" :title="pick('新建章节', 'New Chapter')" width="500px">
      <el-form label-width="80px">
        <el-form-item :label="pick('章节标题', 'Chapter Title')" required>
          <el-input v-model="form.title" :placeholder="pick('例如：条件与循环', 'e.g. Conditionals and Loops')" />
        </el-form-item>
        <el-form-item label="Slug" required>
          <el-input v-model="form.slug" :placeholder="pick('小写字母、数字和短横线，例如 control-flow', 'Lowercase letters, numbers and hyphens, e.g. control-flow')" />
        </el-form-item>
        <el-form-item :label="pick('章节简介', 'Summary')">
          <el-input v-model="form.summary" type="textarea" :rows="2" />
        </el-form-item>
        <el-form-item :label="pick('排序', 'Sort')">
          <el-input-number v-model="form.sort" :min="0" />
        </el-form-item>
        <el-form-item :label="pick('状态', 'Status')">
          <el-select v-model="form.status" style="width: 100%">
            <el-option v-if="isAdmin" :label="pick('已发布', 'Published')" value="published" />
            <el-option :label="pick('审核中（提交管理员审核）', 'In Review (submit for admin review)')" value="review" />
            <el-option :label="pick('草稿', 'Draft')" value="draft" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">{{ pick('取消', 'Cancel') }}</el-button>
        <el-button type="primary" :loading="saving" @click="save">{{ pick('创建并编辑内容', 'Create & Edit Content') }}</el-button>
      </template>
    </el-dialog>
  </div>
</template>
