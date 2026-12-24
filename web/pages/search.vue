<script setup lang="ts">
const route = useRoute()
const router = useRouter()
const { api } = useApi()

const q = computed(() => String(route.query.q || '').trim())
const input = ref(q.value)

watch(q, (value) => {
  input.value = value
})

const { data, pending } = await useAsyncData(
  () => `search-${q.value}`,
  () => api<any>('/search', { query: { q: q.value } })
)

function search() {
  const value = input.value.trim()
  if (!value) return
  router.push({ path: '/search', query: { q: value } })
}

useHead({
  title: () => (q.value ? `搜索：${q.value} - BaldSquad` : '搜索 - BaldSquad')
})
</script>

<template>
  <div>
    <div class="page-head">
      <div class="container">
        <h1 class="page-title">搜索教程</h1>
        <form class="hero-search" style="margin: 16px 0 0; box-shadow: none" @submit.prevent="search">
          <input v-model="input" type="search" placeholder="输入关键字搜索课程或章节…" />
          <button type="submit" class="btn btn-primary">搜索</button>
        </form>
      </div>
    </div>

    <div class="container section">
      <StateBlock v-if="!q" type="empty" icon="🔍" title="请输入关键字开始搜索" description="支持搜索课程标题、简介与教程章节内容" />
      <StateBlock v-else-if="pending" type="loading" title="搜索中…" />
      <template v-else-if="data">
        <p class="muted mb-4">关键字「{{ q }}」共找到 {{ data.total }} 条结果</p>

        <template v-if="data.courses.length">
          <h2 class="section-title mb-4">相关课程</h2>
          <div class="course-grid" style="margin-bottom: 32px">
            <CourseCard v-for="course in data.courses" :key="course.id" :course="course" />
          </div>
        </template>

        <template v-if="data.chapters.length">
          <h2 class="section-title mb-4">相关章节</h2>
          <div class="chapter-list">
            <NuxtLink
              v-for="ch in data.chapters"
              :key="ch.id"
              class="chapter-row"
              :to="`/learn/${ch.course_slug}/${ch.slug}`"
            >
              <span class="chapter-index">📄</span>
              <div class="chapter-row-main">
                <div class="chapter-row-title">{{ ch.title }}</div>
                <div class="chapter-row-summary">{{ ch.snippet }}</div>
              </div>
              <span class="tag">{{ ch.course_title }}</span>
            </NuxtLink>
          </div>
        </template>

        <StateBlock
          v-if="data.total === 0"
          type="empty"
          icon="🔍"
          :title="`没有找到与「${q}」相关的内容`"
          description="换个关键字试试，或浏览全部课程"
        />
      </template>
    </div>
  </div>
</template>
