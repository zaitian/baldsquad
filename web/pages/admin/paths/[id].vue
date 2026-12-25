<script setup lang="ts">
import { ElMessage, ElMessageBox } from 'element-plus'

definePageMeta({
  layout: 'admin',
  middleware: 'admin'
})

const route = useRoute()
const pathId = computed(() => String(route.params.id))
const { api } = useApi()
const { pick } = useLocale()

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
    ElMessage.success(pick('路径课程已保存', 'Path courses saved'))
    await refresh()
  } catch (err) {
    ElMessage.error(getErrorMessage(err, pick('保存失败', 'Failed to save')))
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
    await ElMessageBox.confirm(
      pick(`确定把「${item.title}」从学习路径中移除吗？`, `Are you sure you want to remove "${item.title}" from the learning path?`),
      pick('移除课程', 'Remove Course'),
      { type: 'warning' }
    )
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

const levelText = computed<Record<string, string>>(() => ({
  beginner: pick('入门', 'Beginner'),
  intermediate: pick('进阶', 'Intermediate'),
  advanced: pick('高级', 'Advanced')
}))

useHead({
  title: () =>
    `${data.value?.path?.title || pick('学习路径', 'Learning Path')} - ${pick('课程编排', 'Course Ordering')} - ${pick('BaldSquad 后台', 'BaldSquad Admin')}`
})
</script>

<template>
  <div>
    <div class="admin-toolbar">
      <div>
        <div class="breadcrumb" style="margin-bottom: 6px">
          <NuxtLink to="/admin/paths">{{ pick('学习路径', 'Learning Paths') }}</NuxtLink>
          <span>/</span>
          <span>{{ data?.path?.title || pick('课程编排', 'Course Ordering') }}</span>
        </div>
        <h2 style="margin: 0; font-size: 19px">{{ data?.path?.title }} · {{ pick('课程编排', 'Course Ordering') }}</h2>
        <p class="muted small" style="margin: 2px 0 0">
          <span class="level-badge" :class="`level-${data?.path?.level}`">{{ levelText[data?.path?.level] || data?.path?.level }}</span>
          · {{ pick(`共 ${ordered.length} 门课程，使用 ↑ ↓ 调整学习顺序（调整后自动保存）`, `${ordered.length} courses, use ↑ ↓ to reorder (saved automatically)`) }}
        </p>
      </div>
      <div style="display: flex; gap: 10px; flex-wrap: wrap">
        <NuxtLink v-if="data?.path?.slug" :to="`/path/${data.path.slug}`" target="_blank" class="btn btn-outline">
          {{ pick('前台查看路径 ↗', 'View Path ↗') }}
        </NuxtLink>
      </div>
    </div>

    <StateBlock v-if="pending" type="loading" :title="pick('正在加载路径课程…', 'Loading path courses…')" />

    <template v-else>
      <div class="admin-card" style="margin-bottom: 20px">
        <div class="admin-toolbar">
          <div>
            <h3 style="margin: 0; font-size: 16px">{{ pick('添加课程', 'Add Course') }}</h3>
            <p class="muted small" style="margin: 2px 0 0">{{ pick('选择一门课程加入路径末尾，可在下方调整顺序', 'Pick a course to append to the path; you can reorder it below') }}</p>
          </div>
          <div style="display: flex; gap: 10px; flex-wrap: wrap">
            <el-select v-model="addCourseId" :placeholder="pick('选择要添加的课程', 'Select a course to add')" style="width: 260px" filterable>
              <el-option
                v-for="opt in availableOptions"
                :key="opt.id"
                :label="pick(`${opt.title}（${opt.chapter_count} 章${opt.status === 'published' ? '' : ' · 草稿'}）`, `${opt.title} (${opt.chapter_count} chapters${opt.status === 'published' ? '' : ' · Draft'})`)"
                :value="opt.id"
              />
            </el-select>
            <button class="btn btn-primary" :disabled="!addCourseId || saving" @click="addCourse">{{ pick('+ 添加到路径', '+ Add to Path') }}</button>
          </div>
        </div>

        <div v-if="ordered.length">
          <div v-for="(item, index) in ordered" :key="item.course_id" class="path-admin-row">
            <div class="path-course-order">{{ index + 1 }}</div>
            <div class="path-course-main">
              <div class="path-course-title">
                <span style="font-weight: 600">{{ item.title }}</span>
                <el-tag size="small" :type="item.status === 'published' ? 'success' : 'info'">
                  {{ item.status === 'published' ? pick('已发布', 'Published') : pick('草稿', 'Draft') }}
                </el-tag>
              </div>
              <div class="muted small">{{ item.slug }} · {{ pick(`${item.chapter_count} 个章节`, `${item.chapter_count} chapters`) }}</div>
            </div>
            <div style="display: flex; gap: 6px; flex-shrink: 0">
              <button class="btn btn-outline btn-sm" :disabled="index === 0 || saving" @click="moveCourse(index, -1)">{{ pick('↑ 上移', '↑ Move Up') }}</button>
              <button class="btn btn-outline btn-sm" :disabled="index === ordered.length - 1 || saving" @click="moveCourse(index, 1)">{{ pick('↓ 下移', '↓ Move Down') }}</button>
              <button class="btn btn-ghost btn-sm" :disabled="saving" @click="removeCourse(index)">{{ pick('移除', 'Remove') }}</button>
            </div>
          </div>
        </div>
        <div v-else class="empty-state" style="padding: 24px">{{ pick('路径中还没有课程，请从上方选择课程添加', 'No courses in this path yet. Select a course above to add it.') }}</div>
      </div>
    </template>
  </div>
</template>
