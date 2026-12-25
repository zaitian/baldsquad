<script setup lang="ts">
const route = useRoute()
const router = useRouter()
const { api } = useApi()
const { t, pick } = useLocale()

const category = computed(() => (route.query.category as string) || '')
const level = computed(() => (route.query.level as string) || '')
const page = computed(() => Math.max(1, Number(route.query.page) || 1))

const { data: catData } = await useAsyncData('categories', () => api<any>('/categories'))

const { data, pending, error, refresh } = await useAsyncData(
  () => `courses-${category.value}-${level.value}-${page.value}`,
  () =>
    api<any>('/courses', {
      query: {
        category: category.value || undefined,
        level: level.value || undefined,
        page: page.value,
        page_size: 9
      }
    })
)

const totalPages = computed(() => Math.max(1, Math.ceil((data.value?.total || 0) / 9)))

function updateQuery(patch: Record<string, string | number | undefined>) {
  const query: Record<string, any> = { ...route.query, ...patch }
  if (!query.page || query.page === 1) delete query.page
  if (!query.category) delete query.category
  if (!query.level) delete query.level
  router.push({ path: '/courses', query })
}

const levels = computed(() => [
  { value: '', label: pick('全部难度', 'All levels') },
  { value: 'beginner', label: pick('入门', 'Beginner') },
  { value: 'intermediate', label: pick('进阶', 'Intermediate') },
  { value: 'advanced', label: pick('高级', 'Advanced') }
])

useSeo({
  title: () => `${pick('全部课程', 'All Courses')} - BaldSquad`,
  description: () => pick('浏览 BaldSquad 全部编程课程，按分类与难度筛选，从零基础入门到进阶实战。', 'Browse all BaldSquad programming courses and filter by category and level.'),
  path: '/courses'
})
</script>

<template>
  <div>
    <div class="page-head">
      <div class="container">
        <h1 class="page-title">{{ t('courses.title') }}</h1>
        <p class="page-desc">{{ t('courses.desc', { count: data?.total || 0 }) }}</p>
      </div>
    </div>

    <div class="container section">
      <div class="filter-bar">
        <button class="filter-chip" :class="{ active: !category }" @click="updateQuery({ category: undefined, page: 1 })">{{ t('courses.allCategories') }}</button>
        <button
          v-for="cat in catData?.items || []"
          :key="cat.id"
          class="filter-chip"
          :class="{ active: category === cat.slug }"
          @click="updateQuery({ category: cat.slug, page: 1 })"
        >
          {{ cat.icon }} {{ cat.name }}
        </button>
      </div>

      <div class="filter-bar">
        <button
          v-for="lv in levels"
          :key="lv.value"
          class="filter-chip"
          :class="{ active: level === lv.value }"
          @click="updateQuery({ level: lv.value || undefined, page: 1 })"
        >
          {{ lv.label }}
        </button>
      </div>

      <StateBlock v-if="pending" type="loading" :title="pick('正在加载课程列表…', 'Loading courses…')" />
      <StateBlock v-else-if="error" type="error" :title="pick('课程加载失败', 'Failed to load courses')" :description="pick('请稍后重试', 'Please try again later')">
        <template #action>
          <button type="button" class="btn btn-outline" @click="refresh()">{{ pick('重新加载', 'Reload') }}</button>
        </template>
      </StateBlock>
      <div v-else-if="data?.items?.length" class="course-grid">
        <CourseCard v-for="course in data.items" :key="course.id" :course="course" />
      </div>
      <StateBlock v-else type="empty" icon="🔍" :title="pick('没有找到符合条件的课程', 'No matching courses')" :description="pick('试试切换分类或难度筛选', 'Try changing the category or level filter')" />

      <div v-if="totalPages > 1" class="pagination">
        <button :disabled="page <= 1" @click="updateQuery({ page: page - 1 })">{{ pick('上一页', 'Previous') }}</button>
        <button
          v-for="p in totalPages"
          :key="p"
          :class="{ active: p === page }"
          @click="updateQuery({ page: p })"
        >
          {{ p }}
        </button>
        <button :disabled="page >= totalPages" @click="updateQuery({ page: page + 1 })">{{ pick('下一页', 'Next') }}</button>
      </div>
    </div>
  </div>
</template>
