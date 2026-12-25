<script setup lang="ts">
import { ElMessage, ElMessageBox } from 'element-plus'

definePageMeta({
  layout: 'admin',
  middleware: 'admin'
})

const { api } = useApi()
const { pick } = useLocale()

const { data, pending, refresh } = await useAsyncData('admin-review-chapters', () => api<any>('/admin/review/chapters'))

async function approve(row: any) {
  let note = ''
  try {
    const res = await ElMessageBox.prompt(
      pick('可填写审核说明（选填）', 'Optional review note'),
      pick(`审核通过：${row.title}`, `Approve: ${row.title}`),
      {
        confirmButtonText: pick('通过并发布', 'Approve & publish'),
        cancelButtonText: pick('取消', 'Cancel'),
        inputPlaceholder: pick('例如：内容完整，同意发布', 'e.g. Content is complete, approved for publishing')
      }
    )
    note = res.value || ''
  } catch {
    return
  }
  try {
    await api(`/admin/review/chapters/${row.id}/approve`, { method: 'POST', body: { note } })
    ElMessage.success(pick('已审核通过并发布', 'Approved and published'))
    await refresh()
  } catch (err) {
    ElMessage.error(getErrorMessage(err, pick('操作失败', 'Operation failed')))
  }
}

async function reject(row: any) {
  let note = ''
  try {
    const res = await ElMessageBox.prompt(
      pick('请填写退回修改意见', 'Please describe the changes required'),
      pick(`退回修改：${row.title}`, `Return for revision: ${row.title}`),
      {
        confirmButtonText: pick('退回修改', 'Return for revision'),
        cancelButtonText: pick('取消', 'Cancel'),
        inputPlaceholder: pick('例如：请补充示例代码与练习题', 'e.g. Please add example code and exercises'),
        inputValidator: (value: string) =>
          value && value.trim() ? true : pick('请填写审核意见', 'Please enter a review note')
      }
    )
    note = res.value
  } catch {
    return
  }
  try {
    await api(`/admin/review/chapters/${row.id}/reject`, { method: 'POST', body: { note } })
    ElMessage.success(pick('已退回修改', 'Returned for revision'))
    await refresh()
  } catch (err) {
    ElMessage.error(getErrorMessage(err, pick('操作失败', 'Operation failed')))
  }
}

function formatTime(value: string) {
  const d = new Date(value)
  if (Number.isNaN(d.getTime())) return value
  return d.toLocaleString('zh-CN', { hour12: false })
}

useHead({ title: () => pick('内容审核 - BaldSquad 后台', 'Content review - BaldSquad Admin') })
</script>

<template>
  <div>
    <div class="admin-toolbar">
      <div>
        <h2 style="margin: 0; font-size: 19px">{{ pick('内容审核', 'Content review') }}</h2>
        <p class="muted small" style="margin: 2px 0 0">
          {{
            pick(
              `待审核 ${data?.total || 0} 个章节 · 教师 / 助教提交的章节需审核通过后才会在前台展示`,
              `${data?.total || 0} chapters pending review · Chapters submitted by teachers/assistants are only shown on the site after approval`
            )
          }}
        </p>
      </div>
      <div style="display: flex; gap: 10px">
        <button class="btn btn-outline" @click="refresh()">{{ pick('刷新', 'Refresh') }}</button>
      </div>
    </div>

    <div class="admin-card">
      <el-table
        v-loading="pending"
        :data="data?.items || []"
        style="width: 100%"
        :empty-text="pick('暂无待审核章节', 'No chapters pending review')"
      >
        <el-table-column :label="pick('章节', 'Chapter')" min-width="260">
          <template #default="{ row }">
            <div style="font-weight: 600">{{ row.title }}</div>
            <div class="muted small">{{ row.summary || pick('（未填写简介）', '(No summary)') }}</div>
          </template>
        </el-table-column>
        <el-table-column :label="pick('所属课程', 'Course')" min-width="180">
          <template #default="{ row }">
            <div>{{ row.course_title }}</div>
            <div class="muted small">{{ row.course_slug }}</div>
          </template>
        </el-table-column>
        <el-table-column :label="pick('归属教师', 'Owner')" width="120">
          <template #default="{ row }">
            <span v-if="row.owner_name">{{ row.owner_name }}</span>
            <span v-else class="muted small">{{ pick('未分配', 'Unassigned') }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="quiz_count" :label="pick('题目数', 'Quizzes')" width="80" />
        <el-table-column :label="pick('提交时间', 'Submitted')" width="170">
          <template #default="{ row }">{{ formatTime(row.updated_at) }}</template>
        </el-table-column>
        <el-table-column :label="pick('操作', 'Actions')" width="260" fixed="right">
          <template #default="{ row }">
            <NuxtLink :to="`/admin/chapters/${row.id}`" target="_blank">
              <el-button link type="primary">{{ pick('查看内容', 'View content') }}</el-button>
            </NuxtLink>
            <el-button link type="success" @click="approve(row)">{{ pick('通过', 'Approve') }}</el-button>
            <el-button link type="danger" @click="reject(row)">{{ pick('退回', 'Return') }}</el-button>
          </template>
        </el-table-column>
      </el-table>
    </div>
  </div>
</template>
