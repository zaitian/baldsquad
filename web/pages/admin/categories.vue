<script setup lang="ts">
import { ElMessage, ElMessageBox } from 'element-plus'

definePageMeta({
  layout: 'admin',
  middleware: 'admin'
})

const { api } = useApi()
const { data, pending, refresh } = await useAsyncData('admin-categories', () => api<any>('/admin/categories'))

const dialogVisible = ref(false)
const saving = ref(false)
const editingId = ref<number | null>(null)
const form = reactive({ name: '', slug: '', icon: '', description: '', sort: 0 })

function openCreate() {
  editingId.value = null
  Object.assign(form, { name: '', slug: '', icon: '📚', description: '', sort: 0 })
  dialogVisible.value = true
}

function openEdit(row: any) {
  editingId.value = row.id
  Object.assign(form, {
    name: row.name,
    slug: row.slug,
    icon: row.icon,
    description: row.description,
    sort: row.sort
  })
  dialogVisible.value = true
}

async function save() {
  if (!form.name.trim() || !form.slug.trim()) {
    ElMessage.warning('请填写分类名称和 Slug')
    return
  }
  saving.value = true
  try {
    if (editingId.value) {
      await api(`/admin/categories/${editingId.value}`, { method: 'PUT', body: { ...form } })
      ElMessage.success('分类已更新')
    } else {
      await api('/admin/categories', { method: 'POST', body: { ...form } })
      ElMessage.success('分类已创建')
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
    await ElMessageBox.confirm(`确定删除分类「${row.name}」吗？`, '删除确认', { type: 'warning' })
  } catch {
    return
  }
  try {
    await api(`/admin/categories/${row.id}`, { method: 'DELETE' })
    ElMessage.success('分类已删除')
    await refresh()
  } catch (err) {
    ElMessage.error(getErrorMessage(err, '删除失败'))
  }
}

useHead({ title: '分类管理 - BaldSquad 后台' })
</script>

<template>
  <div>
    <div class="admin-toolbar">
      <div>
        <h2 style="margin: 0; font-size: 19px">分类管理</h2>
        <p class="muted small" style="margin: 2px 0 0">管理教程的顶层分类</p>
      </div>
      <button class="btn btn-primary" @click="openCreate">+ 新建分类</button>
    </div>

    <div class="admin-card">
      <el-table v-loading="pending" :data="data?.items || []" style="width: 100%">
        <el-table-column prop="id" label="ID" width="70" />
        <el-table-column label="图标" width="70">
          <template #default="{ row }"><span style="font-size: 20px">{{ row.icon }}</span></template>
        </el-table-column>
        <el-table-column prop="name" label="名称" min-width="120" />
        <el-table-column prop="slug" label="Slug" min-width="120" />
        <el-table-column prop="description" label="描述" min-width="220" show-overflow-tooltip />
        <el-table-column prop="sort" label="排序" width="80" />
        <el-table-column prop="course_count" label="课程数" width="90" />
        <el-table-column label="操作" width="150" fixed="right">
          <template #default="{ row }">
            <el-button link type="primary" @click="openEdit(row)">编辑</el-button>
            <el-button link type="danger" @click="remove(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </div>

    <el-dialog v-model="dialogVisible" :title="editingId ? '编辑分类' : '新建分类'" width="480px">
      <el-form label-width="80px">
        <el-form-item label="名称" required>
          <el-input v-model="form.name" placeholder="例如：前端开发" />
        </el-form-item>
        <el-form-item label="Slug" required>
          <el-input v-model="form.slug" placeholder="小写字母、数字和短横线，例如 frontend" />
        </el-form-item>
        <el-form-item label="图标">
          <el-input v-model="form.icon" placeholder="可以填写 emoji，例如 🎨" />
        </el-form-item>
        <el-form-item label="描述">
          <el-input v-model="form.description" type="textarea" :rows="3" placeholder="分类简介" />
        </el-form-item>
        <el-form-item label="排序">
          <el-input-number v-model="form.sort" :min="0" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="save">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>
