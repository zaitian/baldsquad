<script setup lang="ts">
import { ElMessage, ElMessageBox } from 'element-plus'

definePageMeta({
  layout: 'admin',
  middleware: 'admin'
})

const route = useRoute()
const pathId = computed(() => String(route.params.id))
const { api } = useApi()

const { data, pending, refresh } = await useAsyncData(
  () => `admin-path-${pathId.value}`,
  () => api<any>(`/admin/paths/${pathId.value}`)
)

const ordered = ref<any[]>([])
const addCourseId = ref<number | undefined>(undefined)
const saving = ref(false)

watch(
  data,
  () => {
    ordered.value = (data.value?.courses || []).map((item: any) => ({ ...item }))
  },
  { immediate: true }
)

const availableOptions = computed(() => {
  const options = data.value?.options || []
  return options.filter((opt: any) => !ordered.value.some((item: any) => item.course_id === opt.id))
})

async function saveCourses() {
  saving.value = true
  try {
    await api(`/admin/paths/${pathId.value}/courses`, {
      method: 'PUT',
      body: { course_ids: ordered.value.map((item) => item.course_id) }
    })
    ElMessage.success('路径课程已保存')
    await refresh()
  } catch (err) {
    ElMessage.error(getErrorMessage(err, '保存失败'))
  } finally {
    saving.value = false
  }
}

function moveCourse(index: number, delta: number) {
  const target = index + delta
  if (target < 0 || target >= ordered.value.length) return
  const next = [...ordered.value]
  ;[next[index], next[target]] = [next[target]!, next[index]!]
  ordered.value = next
  saveCourses()
}

async function removeCourse(index: number) {
  const item = ordered.value[index]
  if (!item) return
  try {
    await ElMessageBox.confirm(`确定把「${item.title}」从学习路径中移除吗？`, '移除课程', { type: 'warning' })
  } catch {
    return
  }
  ordered.value = ordered.value.filter((_, i) => i !== index)
  await saveCourses()
}

async function addCourse() {
  if (!addCourseId.value) return
  const opt = (data.value?.options || []).find((o: any) => o.id === addCourseId.value)
  if (!opt) return
  ordered.value = [...ordered.value, {
    course_id: opt.id,
    title: opt.title,
    slug: opt.slug,
    status: opt.status,
    chapter_count: opt.chapter_count
  }]
  addCourseId.value = undefined
  await saveCourses()
}

const levelText: Record<string, string> = { beginner: '入门', intermediate: '进阶', advanced: '高级' }

useHead({ title: () => `${data.value?.path?.title || '学习路径'} - 课程编排 - BaldSquad 后台` })
</script>

<template>
  <div>
    <div class="admin-toolbar">
      <div>
        <div class="breadcrumb" style="margin-bottom: 6px">
          <NuxtLink to="/admin/paths">学习路径</NuxtLink>
          <span>/</span>
          <span>{{ data?.path?.title || '课程编排' }}</span>
        </div>
        <h2 style="margin: 0; font-size: 19px">{{ data?.path?.title }} · 课程编排</h2>
        <p class="muted small" style="margin: 2px 0 0">
          <span class="level-badge" :class="`level-${data?.path?.level}`">{{ levelText[data?.path?.level] || data?.path?.level }}</span>
          · 共 {{ ordered.length }} 门课程，使用 ↑ ↓ 调整学习顺序（调整后自动保存）
        </p>
      </div>
      <div style="display: flex; gap: 10px; flex-wrap: wrap">
        <NuxtLink v-if="data?.path?.slug" :to="`/path/${data.path.slug}`" target="_blank" class="btn btn-outline">
          前台查看路径 ↗
        </NuxtLink>
      </div>
    </div>

    <StateBlock v-if="pending" type="loading" title="正在加载路径课程…" />

    <template v-else>
      <div class="admin-card" style="margin-bottom: 20px">
        <div class="admin-toolbar">
          <div>
            <h3 style="margin: 0; font-size: 16px">添加课程</h3>
            <p class="muted small" style="margin: 2px 0 0">选择一门课程加入路径末尾，可在下方调整顺序</p>
          </div>
          <div style="display: flex; gap: 10px; flex-wrap: wrap">
            <el-select v-model="addCourseId" placeholder="选择要添加的课程" style="width: 260px" filterable>
              <el-option
                v-for="opt in availableOptions"
                :key="opt.id"
                :label="`${opt.title}（${opt.chapter_count} 章${opt.status === 'published' ? '' : ' · 草稿'}）`"
                :value="opt.id"
              />
            </el-select>
            <button class="btn btn-primary" :disabled="!addCourseId || saving" @click="addCourse">+ 添加到路径</button>
          </div>
        </div>

        <div v-if="ordered.length">
          <div v-for="(item, index) in ordered" :key="item.course_id" class="path-admin-row">
            <div class="path-course-order">{{ index + 1 }}</div>
            <div class="path-course-main">
              <div class="path-course-title">
                <span style="font-weight: 600">{{ item.title }}</span>
                <el-tag size="small" :type="item.status === 'published' ? 'success' : 'info'">
                  {{ item.status === 'published' ? '已发布' : '草稿' }}
                </el-tag>
              </div>
              <div class="muted small">{{ item.slug }} · {{ item.chapter_count }} 个章节</div>
            </div>
            <div style="display: flex; gap: 6px; flex-shrink: 0">
              <button class="btn btn-outline btn-sm" :disabled="index === 0 || saving" @click="moveCourse(index, -1)">↑ 上移</button>
              <button class="btn btn-outline btn-sm" :disabled="index === ordered.length - 1 || saving" @click="moveCourse(index, 1)">↓ 下移</button>
              <button class="btn btn-ghost btn-sm" :disabled="saving" @click="removeCourse(index)">移除</button>
            </div>
          </div>
        </div>
        <div v-else class="empty-state" style="padding: 24px">路径中还没有课程，请从上方选择课程添加</div>
      </div>
    </template>
  </div>
</template>
