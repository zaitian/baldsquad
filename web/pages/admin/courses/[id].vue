<script setup lang="ts">
import { ElMessage, ElMessageBox } from 'element-plus'

definePageMeta({
  layout: 'admin',
  middleware: 'admin'
})

const route = useRoute()
const courseId = computed(() => String(route.params.id))
const { api } = useApi()

const { data, pending, refresh } = await useAsyncData(
  () => `admin-course-chapters-${courseId.value}`,
  () => api<any>(`/admin/courses/${courseId.value}/chapters`)
)

const dialogVisible = ref(false)
const saving = ref(false)
const form = reactive({ title: '', slug: '', summary: '', sort: 0, status: 'published' })

function openCreate() {
  Object.assign(form, { title: '', slug: '', summary: '', sort: 0, status: 'published' })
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
      <div style="display: flex; gap: 10px">
        <NuxtLink v-if="data?.course?.slug" :to="`/course/${data.course.slug}`" target="_blank" class="btn btn-outline">
          前台查看课程 ↗
        </NuxtLink>
        <button class="btn btn-primary" @click="openCreate">+ 新建章节</button>
      </div>
    </div>

    <div class="admin-card">
      <el-table v-loading="pending" :data="data?.items || []" style="width: 100%">
        <el-table-column prop="sort" label="排序" width="70" />
        <el-table-column label="章节" min-width="240">
          <template #default="{ row }">
            <div style="font-weight: 600">{{ row.title }}</div>
            <div class="muted small">{{ row.slug }}<span v-if="row.source_path"> · 来源：{{ row.source_path }}</span></div>
          </template>
        </el-table-column>
        <el-table-column label="状态" width="90">
          <template #default="{ row }">
            <el-tag :type="row.status === 'published' ? 'success' : 'info'" size="small">
              {{ row.status === 'published' ? '已发布' : '草稿' }}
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
            <el-option label="已发布" value="published" />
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
