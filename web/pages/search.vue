<script setup lang="ts">
const route = useRoute()
const router = useRouter()
const { api } = useApi()
const { t, pick } = useLocale()

const q = computed(() => String(route.query.q || '').trim())
const type = computed(() => {
  const value = String(route.query.type || 'all')
  return ['all', 'course', 'chapter'].includes(value) ? value : 'all'
})
const category = computed(() => String(route.query.category || '').trim())
const level = computed(() => {
  const value = String(route.query.level || '')
  return ['beginner', 'intermediate', 'advanced'].includes(value) ? value : ''
})
const input = ref(q.value)

watch(q, (value) => {
  input.value = value
})

const levelOptions = computed(() => [
  { value: 'beginner', label: pick('入门', 'Beginner') },
  { value: 'intermediate', label: pick('进阶', 'Intermediate') },
  { value: 'advanced', label: pick('高级', 'Advanced') }
])
const typeOptions = computed(() => [
  { value: 'all', label: pick('全部', 'All') },
  { value: 'course', label: pick('课程', 'Courses') },
  { value: 'chapter', label: pick('章节', 'Chapters') }
])

function levelLabel(value: string) {
  return levelOptions.value.find((item) => item.value === value)?.label || value
}

const { data: categories } = await useAsyncData('search-categories', () => api<any>('/categories'))
const { data: hot } = await useAsyncData('search-hot', () => api<any>('/search/hot'))

const { data, pending } = await useAsyncData(
  () => `search-${q.value}-${type.value}-${category.value}-${level.value}`,
  () =>
    api<any>('/search', {
      query: {
        q: q.value || undefined,
        type: type.value !== 'all' ? type.value : undefined,
        category: category.value || undefined,
        level: level.value || undefined
      }
    })
)

const hotKeywords = computed(() => hot.value?.items || [])

function search() {
  const value = input.value.trim()
  if (!value) return
  router.push({ path: '/search', query: { q: value } })
}

function searchKeyword(keyword: string) {
  router.push({ path: '/search', query: { q: keyword } })
}

function applyFilters(next: { type?: string; category?: string; level?: string }) {
  const nextType = next.type ?? type.value
  const nextCategory = next.category ?? category.value
  const nextLevel = next.level ?? level.value
  const query: Record<string, string> = {}
  if (q.value) query.q = q.value
  if (nextType !== 'all') query.type = nextType
  if (nextCategory) query.category = nextCategory
  if (nextLevel) query.level = nextLevel
  router.push({ path: '/search', query })
}

useSeo({
  title: () => (q.value ? pick(`搜索：${q.value} - BaldSquad`, `Search: ${q.value} - BaldSquad`) : pick('搜索 - BaldSquad', 'Search - BaldSquad')),
  description: () => (q.value
    ? pick(`在 BaldSquad 搜索「${q.value}」相关的课程与章节`, `Search BaldSquad courses and chapters for “${q.value}”`)
    : pick('搜索 BaldSquad 课程与教程章节', 'Search BaldSquad courses and tutorial chapters')),
  path: () => (q.value ? `/search?q=${encodeURIComponent(q.value)}` : '/search'),
  noindex: true
})
</script>

<template>
  <div>
    <div class="page-head">
      <div class="container">
        <h1 class="page-title">{{ t('search.title') }}</h1>
        <form class="hero-search" style="margin: 16px 0 0; box-shadow: none" @submit.prevent="search">
          <input v-model="input" type="search" :placeholder="t('search.placeholder')" />
          <button type="submit" class="btn btn-primary">{{ t('search.submit') }}</button>
        </form>
      </div>
    </div>

    <div class="container section">
      <template v-if="!q">
        <div v-if="hotKeywords.length" class="hot-keywords">
          <h2 class="section-title mb-4">{{ t('search.hot') }}</h2>
          <div class="hot-keywords-list">
            <button v-for="item in hotKeywords" :key="item.keyword" class="hot-keyword-chip" @click="searchKeyword(item.keyword)">
              {{ item.keyword }}
            </button>
          </div>
        </div>
        <StateBlock type="empty" icon="🔍" :title="t('search.noQuery')" :description="t('search.noQueryDesc')" />
      </template>

      <template v-else>
        <div class="search-filters">
          <div class="search-filter-group">
            <button
              v-for="option in typeOptions"
              :key="option.value"
              class="filter-chip"
              :class="{ active: type === option.value }"
              @click="applyFilters({ type: option.value })"
            >
              {{ option.label }}
            </button>
          </div>
          <div class="search-filter-selects">
            <select class="form-input search-select" :value="category" :aria-label="pick('按分类筛选', 'Filter by category')" @change="applyFilters({ category: ($event.target as HTMLSelectElement).value })">
              <option value="">{{ pick('全部分类', 'All categories') }}</option>
              <option v-for="item in categories?.items || []" :key="item.slug" :value="item.slug">{{ item.name }}</option>
            </select>
            <select class="form-input search-select" :value="level" :aria-label="pick('按难度筛选', 'Filter by level')" @change="applyFilters({ level: ($event.target as HTMLSelectElement).value })">
              <option value="">{{ pick('全部难度', 'All levels') }}</option>
              <option v-for="option in levelOptions" :key="option.value" :value="option.value">{{ option.label }}</option>
            </select>
          </div>
        </div>

        <StateBlock v-if="pending" type="loading" :title="pick('搜索中…', 'Searching…')" />
        <template v-else-if="data">
          <p class="muted mb-4 search-meta">
            {{ t('search.found', { q, total: data.total }) }}
            <span class="muted small">· {{ pick(`耗时 ${data.took_ms} ms`, `took ${data.took_ms} ms`) }}</span>
          </p>

          <template v-if="data.courses.length">
            <h2 class="section-title mb-4">{{ t('search.coursesHeading') }}</h2>
            <div class="search-course-grid" style="margin-bottom: 32px">
              <NuxtLink v-for="course in data.courses" :key="course.id" :to="`/course/${course.slug}`" class="search-course-card">
                <div class="search-course-title" v-html="course.title_highlight || course.title"></div>
                <div class="search-course-summary" v-html="course.summary_highlight || course.summary"></div>
                <div class="search-course-meta">
                  <span class="tag">{{ course.category?.name }}</span>
                  <span class="tag">{{ levelLabel(course.level) }}</span>
                  <span class="muted small">{{ pick(`${course.chapter_count} 章`, `${course.chapter_count} lessons`) }}</span>
                </div>
              </NuxtLink>
            </div>
          </template>

          <template v-if="data.chapters.length">
            <h2 class="section-title mb-4">{{ t('search.chaptersHeading') }}</h2>
            <div class="chapter-list">
              <NuxtLink
                v-for="ch in data.chapters"
                :key="ch.id"
                class="chapter-row search-chapter-row"
                :to="`/learn/${ch.course_slug}/${ch.slug}`"
              >
                <span class="chapter-index">📄</span>
                <div class="chapter-row-main">
                  <div class="chapter-row-title" v-html="ch.title_highlight || ch.title"></div>
                  <div class="chapter-row-summary" v-html="ch.snippet_highlight || ch.snippet"></div>
                </div>
                <span class="tag">{{ ch.course_title }}</span>
              </NuxtLink>
            </div>
          </template>

          <template v-if="data.total === 0">
            <StateBlock
              type="empty"
              icon="🔍"
              :title="t('search.noResults', { q })"
              :description="t('search.noResultsDesc')"
            />
            <div v-if="hotKeywords.length" class="hot-keywords hot-keywords-empty">
              <div class="hot-keywords-list">
                <button v-for="item in hotKeywords" :key="item.keyword" class="hot-keyword-chip" @click="searchKeyword(item.keyword)">
                  {{ item.keyword }}
                </button>
              </div>
            </div>
          </template>
        </template>
      </template>
    </div>
  </div>
</template>
