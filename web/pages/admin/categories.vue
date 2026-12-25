<script setup lang="ts">
import { ElMessage, ElMessageBox } from 'element-plus'

definePageMeta({
  layout: 'admin',
  middleware: 'admin'
})

const { api } = useApi()
const { pick } = useLocale()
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
    ElMessage.warning(pick('请填写分类名称和 Slug', 'Please fill in the category name and Slug'))
    return
  }
  saving.value = true
  try {
    if (editingId.value) {
      await api(`/admin/categories/${editingId.value}`, { method: 'PUT', body: { ...form } })
      ElMessage.success(pick('分类已更新', 'Category updated'))
    } else {
      await api('/admin/categories', { method: 'POST', body: { ...form } })
      ElMessage.success(pick('分类已创建', 'Category created'))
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
      pick(`确定删除分类「${row.name}」吗？`, `Are you sure you want to delete category "${row.name}"?`),
      pick('删除确认', 'Confirm Deletion'),
      { type: 'warning' }
    )
  } catch {
    return
  }
  try {
    await api(`/admin/categories/${row.id}`, { method: 'DELETE' })
    ElMessage.success(pick('分类已删除', 'Category deleted'))
    await refresh()
  } catch (err) {
    ElMessage.error(getErrorMessage(err, pick('删除失败', 'Failed to delete')))
  }
}

useHead({ title: () => pick('分类管理 - BaldSquad 后台', 'Category Management - BaldSquad Admin') })
</script>

<template>
  <div>
    <div class="admin-toolbar">
      <div>
        <h2 style="margin: 0; font-size: 19px">{{ pick('分类管理', 'Category Management') }}</h2>
        <p class="muted small" style="margin: 2px 0 0">{{ pick('管理教程的顶层分类', 'Manage top-level categories for tutorials') }}</p>
      </div>
      <button class="btn btn-primary" @click="openCreate">{{ pick('+ 新建分类', '+ New Category') }}</button>
    </div>

    <div class="admin-card">
      <el-table v-loading="pending" :data="data?.items || []" style="width: 100%">
        <el-table-column prop="id" label="ID" width="70" />
        <el-table-column :label="pick('图标', 'Icon')" width="70">
          <template #default="{ row }"><span style="font-size: 20px">{{ row.icon }}</span></template>
        </el-table-column>
        <el-table-column prop="name" :label="pick('名称', 'Name')" min-width="120" />
        <el-table-column prop="slug" label="Slug" min-width="120" />
        <el-table-column prop="description" :label="pick('描述', 'Description')" min-width="220" show-overflow-tooltip />
        <el-table-column prop="sort" :label="pick('排序', 'Sort')" width="80" />
        <el-table-column prop="course_count" :label="pick('课程数', 'Courses')" width="90" />
        <el-table-column :label="pick('操作', 'Actions')" width="150" fixed="right">
          <template #default="{ row }">
            <el-button link type="primary" @click="openEdit(row)">{{ pick('编辑', 'Edit') }}</el-button>
            <el-button link type="danger" @click="remove(row)">{{ pick('删除', 'Delete') }}</el-button>
          </template>
        </el-table-column>
      </el-table>
    </div>

    <el-dialog v-model="dialogVisible" :title="editingId ? pick('编辑分类', 'Edit Category') : pick('新建分类', 'New Category')" width="480px">
      <el-form label-width="80px">
        <el-form-item :label="pick('名称', 'Name')" required>
          <el-input v-model="form.name" :placeholder="pick('例如：前端开发', 'e.g. Frontend Development')" />
        </el-form-item>
        <el-form-item label="Slug" required>
          <el-input v-model="form.slug" :placeholder="pick('小写字母、数字和短横线，例如 frontend', 'Lowercase letters, numbers and hyphens, e.g. frontend')" />
        </el-form-item>
        <el-form-item :label="pick('图标', 'Icon')">
          <el-input v-model="form.icon" :placeholder="pick('可以填写 emoji，例如 🎨', 'An emoji, e.g. 🎨')" />
        </el-form-item>
        <el-form-item :label="pick('描述', 'Description')">
          <el-input v-model="form.description" type="textarea" :rows="3" :placeholder="pick('分类简介', 'Category summary')" />
        </el-form-item>
        <el-form-item :label="pick('排序', 'Sort')">
          <el-input-number v-model="form.sort" :min="0" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">{{ pick('取消', 'Cancel') }}</el-button>
        <el-button type="primary" :loading="saving" @click="save">{{ pick('保存', 'Save') }}</el-button>
      </template>
    </el-dialog>
  </div>
</template>
