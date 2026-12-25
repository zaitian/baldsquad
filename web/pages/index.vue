<script setup lang="ts">
const { api } = useApi()
const { t, pick } = useLocale()
const { siteConfig } = useSiteConfig()
const { data, error, pending, refresh } = await useAsyncData('home', () => api<any>('/home'))
const { data: pathsData } = await useAsyncData('home-paths', () => api<any>('/paths'))
const keyword = ref('')

function search() {
  const q = keyword.value.trim()
  if (q) navigateTo({ path: '/search', query: { q } })
}

const config = useRuntimeConfig()
const siteUrl = computed(() => String(config.public.siteUrl || 'http://localhost:3000').replace(/\/+$/, ''))

useSeo({
  title: () => `${siteConfig.value.site_name || 'BaldSquad'} · 编程学习教程`,
  description: () => siteConfig.value.description || 'BaldSquad 在线教程：JavaScript、Vue、Go、Python、SQL 零基础入门，支持在线运行代码与测验练习。',
  path: '/',
  jsonLd: () => [
    {
      '@context': 'https://schema.org',
      '@type': 'WebSite',
      name: 'BaldSquad',
      url: siteUrl.value,
      inLanguage: 'zh-CN',
      potentialAction: {
        '@type': 'SearchAction',
        target: `${siteUrl.value}/search?q={search_term_string}`,
        'query-input': 'required name=search_term_string'
      }
    },
    buildOrganizationJsonLd(siteUrl.value)
  ]
})
</script>

<template>
  <div>
    <section class="hero">
      <div class="container">
        <div class="hero-badge">{{ t('home.badge') }}</div>
        <h1 class="hero-title">
          {{ t('home.heroTitlePrefix') }} <span class="highlight">{{ siteConfig.site_name || 'BaldSquad' }}</span> {{ t('home.heroTitleSuffix') }}
        </h1>
        <p class="hero-sub">{{ t('home.heroSub') }}</p>
        <form class="hero-search" @submit.prevent="search">
          <input v-model="keyword" type="search" :placeholder="t('home.searchPlaceholder')" />
          <button type="submit" class="btn btn-primary" style="padding: 10px 22px">{{ t('action.search') }}</button>
        </form>
        <div v-if="data?.stats" class="hero-stats">
          <div class="hero-stat">
            <div class="num">{{ data.stats.courses }}</div>
            <div class="label">{{ t('home.statsCourses') }}</div>
          </div>
          <div class="hero-stat">
            <div class="num">{{ data.stats.chapters }}</div>
            <div class="label">{{ t('home.statsChapters') }}</div>
          </div>
          <div class="hero-stat">
            <div class="num">{{ data.stats.users }}</div>
            <div class="label">{{ t('home.statsLearners') }}</div>
          </div>
        </div>
      </div>
    </section>

    <section v-if="pending" class="container section">
      <StateBlock type="loading" :title="t('home.loading')" />
    </section>

    <section v-else-if="error" class="container section">
      <StateBlock type="error" :title="t('home.loadError')" :description="pick('请确认后端服务已启动后重试', 'Please make sure the backend service is running and try again')">
        <template #action>
          <button type="button" class="btn btn-outline" @click="refresh()">{{ t('home.retry') }}</button>
        </template>
      </StateBlock>
    </section>

    <template v-else-if="data">
      <section class="section container">
        <div class="section-head">
          <div>
            <h2 class="section-title">{{ t('home.categoriesTitle') }}</h2>
            <p class="section-desc">{{ t('home.categoriesDesc') }}</p>
          </div>
          <NuxtLink to="/courses" class="section-more">{{ t('home.viewAllCourses') }}</NuxtLink>
        </div>
        <div class="category-grid">
          <NuxtLink
            v-for="cat in data.categories"
            :key="cat.id"
            :to="`/category/${cat.slug}`"
            class="category-card"
          >
            <div class="category-icon">{{ cat.icon || '📚' }}</div>
            <h3 class="category-name">{{ cat.name }}</h3>
            <p class="category-desc">{{ cat.description }}</p>
            <span class="category-count">{{ pick(`${cat.course_count} 门课程 →`, `${cat.course_count} courses →`) }}</span>
          </NuxtLink>
        </div>
      </section>

      <section v-if="pathsData?.items?.length" class="section container" style="padding-top: 0">
        <div class="section-head">
          <div>
            <h2 class="section-title">{{ t('home.pathsTitle') }}</h2>
            <p class="section-desc">{{ t('home.pathsDesc') }}</p>
          </div>
          <NuxtLink to="/paths" class="section-more">{{ t('home.viewAllPaths') }}</NuxtLink>
        </div>
        <div class="path-grid">
          <NuxtLink v-for="path in pathsData.items" :key="path.id" :to="`/path/${path.slug}`" class="path-card">
            <div class="path-card-head">
              <span class="path-cover">{{ path.cover || '🧭' }}</span>
              <div>
                <h3 class="path-title">{{ path.title }}</h3>
                <div class="course-meta">
                  <span>{{ pick(`${path.course_count} 门课程`, `${path.course_count} courses`) }}</span>
                  <span>· {{ pick(`${path.total_chapters} 个章节`, `${path.total_chapters} lessons`) }}</span>
                </div>
              </div>
            </div>
            <p class="path-summary">{{ path.summary }}</p>
            <span class="section-more">{{ pick('查看路径 →', 'View path →') }}</span>
          </NuxtLink>
        </div>
      </section>

      <section class="section container" style="padding-top: 0">
        <div class="section-head">
          <div>
            <h2 class="section-title">{{ t('home.recommendedTitle') }}</h2>
            <p class="section-desc">{{ pick('从零开始的系统化学习路径', 'Structured learning paths that start from scratch') }}</p>
          </div>
          <NuxtLink to="/courses" class="section-more">{{ pick('更多课程 →', 'More courses →') }}</NuxtLink>
        </div>
        <div v-if="data.courses.length" class="course-grid">
          <CourseCard v-for="course in data.courses" :key="course.id" :course="course" />
        </div>
        <StateBlock v-else type="empty" :title="pick('还没有课程', 'No courses yet')" :description="pick('请先到后台同步或创建课程', 'Sync or create courses in the admin panel first')" />
      </section>
    </template>
  </div>
</template>
