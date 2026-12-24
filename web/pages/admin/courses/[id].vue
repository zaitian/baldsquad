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

const actionLabels: Record<string, string> = {
  publish: '发布',
  review: '设为审核中',
  draft: '设为草稿',
  delete: '删除'
}

async function batch(action: string) {
  if (!selected.value.length) {
    ElMessage.warning('请先选择要操作的章节')
    return
  }
  if (action === 'delete') {
    try {
      await ElMessageBox.confirm(`确定删除选中的 ${selected.value.length} 个章节吗？其题目、评论与学习记录也会被删除。`, '批量删除确认', { type: 'warning' })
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
    ElMessage.success(`已${actionLabels[action]} ${res.affected} 个章节`)
    await refresh()
  } catch (err) {
    ElMessage.error(getErrorMessage(err, '批量操作失败'))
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
    ElMessage.error(getErrorMessage(err, '导出课程失败'))
  }
}

const statusText: Record<string, string> = { published: '已发布', review: '审核中', draft: '草稿' }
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
    ElMessage.warning('请填写章节标题和 Slug')
    return
  }
  saving.value = true
  try {
    const res = await api<any>(`/admin/courses/${courseId.value}/chapters`, {
      method: 'POST',
      body: { ...form, content: `# ${form.title}\n\n在这里编写章节内容…\n` }
    })
    ElMessage.success('章节已创建，正在打开编辑器')
    dialogVisible.value = false
    await navigateTo(`/admin/chapters/${res.chapter.id}`)
  } catch (err) {
    ElMessage.error(getErrorMessage(err, '创建章节失败'))
  } finally {
    saving.value = false
  }
}

async function remove(row: any) {
  try {
    await ElMessageBox.confirm(`确定删除章节「${row.title}」吗？其题目、评论和学习记录也会被删除。`, '删除确认', { type: 'warning' })
  } catch {
    return
  }
  try {
    await api(`/admin/chapters/${row.id}`, { method: 'DELETE' })
    ElMessage.success('章节已删除')
    await refresh()
  } catch (err) {
    ElMessage.error(getErrorMessage(err, '删除失败'))
  }
}

useHead({
  title: () => `${data.value?.course?.title || '课程'} - 章节管理 - BaldSquad 后台`
})
</script>

<template>
  <div>
    <div class="admin-toolbar">
      <div>
        <div class="breadcrumb" style="margin-bottom: 6px">
          <NuxtLink to="/admin/courses">课程管理</NuxtLink>
          <span>/</span>
          <span>{{ data?.course?.title || '章节管理' }}</span>
        </div>
        <h2 style="margin: 0; font-size: 19px">{{ data?.course?.title }} · 章节列表</h2>
        <p class="muted small" style="margin: 2px 0 0">共 {{ data?.items?.length || 0 }} 个章节</p>
      </div>
      <div style="display: flex; gap: 10px; flex-wrap: wrap">
        <NuxtLink v-if="data?.course?.slug" :to="`/course/${data.course.slug}`" target="_blank" class="btn btn-outline">
          前台查看课程 ↗
        </NuxtLink>
        <button class="btn btn-outline" @click="exportCourse">导出课程 zip</button>
        <button class="btn btn-primary" @click="openCreate">+ 新建章节</button>
      </div>
    </div>

    <div class="admin-card">
      <div class="admin-toolbar">
        <div style="display: flex; gap: 10px; flex-wrap: wrap">
          <el-select v-model="status" placeholder="全部状态" clearable style="width: 130px" @change="search">
            <el-option label="已发布" value="published" />
            <el-option label="审核中" value="review" />
            <el-option label="草稿" value="draft" />
          </el-select>
          <el-input
            v-model="keyword"
            placeholder="搜索章节标题 / Slug"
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
          <button class="btn btn-outline btn-sm" :disabled="batching" @click="batch('review')">批量审核中</button>
          <button class="btn btn-outline btn-sm" :disabled="batching" @click="batch('draft')">批量草稿</button>
          <button class="btn btn-outline btn-sm" :disabled="batching" @click="batch('delete')">批量删除</button>
        </div>
      </div>

      <el-table v-loading="pending" :data="data?.items || []" style="width: 100%" @selection-change="onSelectionChange">
        <el-table-column v-if="isAdmin" type="selection" width="46" />
        <el-table-column prop="sort" label="排序" width="70" />
        <el-table-column label="章节" min-width="240">
          <template #default="{ row }">
            <div style="font-weight: 600">{{ row.title }}</div>
            <div class="muted small">{{ row.slug }}<span v-if="row.source_path"> · 来源：{{ row.source_path }}</span></div>
          </template>
        </el-table-column>
        <el-table-column label="状态" width="90">
          <template #default="{ row }">
            <el-tag :type="statusTagType[row.status] || 'info'" size="small">
              {{ statusText[row.status] || row.status }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="quiz_count" label="题目数" width="90" />
        <el-table-column label="更新时间" width="170">
          <template #default="{ row }">{{ new Date(row.updated_at).toLocaleString('zh-CN', { hour12: false }) }}</template>
        </el-table-column>
        <el-table-column label="操作" width="190" fixed="right">
          <template #default="{ row }">
            <NuxtLink :to="`/admin/chapters/${row.id}`">
              <el-button link type="primary">编辑内容</el-button>
            </NuxtLink>
            <el-button link type="danger" @click="remove(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </div>

    <el-dialog v-model="dialogVisible" title="新建章节" width="500px">
      <el-form label-width="80px">
        <el-form-item label="章节标题" required>
          <el-input v-model="form.title" placeholder="例如：条件与循环" />
        </el-form-item>
        <el-form-item label="Slug" required>
          <el-input v-model="form.slug" placeholder="小写字母、数字和短横线，例如 control-flow" />
        </el-form-item>
        <el-form-item label="章节简介">
          <el-input v-model="form.summary" type="textarea" :rows="2" />
        </el-form-item>
        <el-form-item label="排序">
          <el-input-number v-model="form.sort" :min="0" />
        </el-form-item>
        <el-form-item label="状态">
          <el-select v-model="form.status" style="width: 100%">
            <el-option v-if="isAdmin" label="已发布" value="published" />
            <el-option label="审核中（提交管理员审核）" value="review" />
            <el-option label="草稿" value="draft" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="save">创建并编辑内容</el-button>
      </template>
    </el-dialog>
  </div>
</template>
