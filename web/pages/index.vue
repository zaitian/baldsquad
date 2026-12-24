<script setup lang="ts">
const { api } = useApi()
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
  title: 'BaldSquad · 编程学习教程',
  description: 'BaldSquad 在线教程：JavaScript、Vue、Go、Python、SQL 零基础入门，支持在线运行代码与测验练习。',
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
        <div class="hero-badge">✨ 边看边练 · 零基础也能学会</div>
        <h1 class="hero-title">学编程，从 <span class="highlight">BaldSquad</span> 开始</h1>
        <p class="hero-sub">结构化图文教程 + 可在线运行的代码示例 + 随堂测验，帮你真正掌握每一项技能。</p>
        <form class="hero-search" @submit.prevent="search">
          <input v-model="keyword" type="search" placeholder="搜索教程，例如：JavaScript、Go、SQL…" />
          <button type="submit" class="btn btn-primary" style="padding: 10px 22px">搜索</button>
        </form>
        <div v-if="data?.stats" class="hero-stats">
          <div class="hero-stat">
            <div class="num">{{ data.stats.courses }}</div>
            <div class="label">精品课程</div>
          </div>
          <div class="hero-stat">
            <div class="num">{{ data.stats.chapters }}</div>
            <div class="label">教程章节</div>
          </div>
          <div class="hero-stat">
            <div class="num">{{ data.stats.users }}</div>
            <div class="label">学习伙伴</div>
          </div>
        </div>
      </div>
    </section>

    <section v-if="pending" class="container section">
      <StateBlock type="loading" title="正在加载首页内容…" />
    </section>

    <section v-else-if="error" class="container section">
      <StateBlock type="error" title="数据加载失败" description="请确认后端服务已启动后重试">
        <template #action>
          <button type="button" class="btn btn-outline" @click="refresh()">重新加载</button>
        </template>
      </StateBlock>
    </section>

    <template v-else-if="data">
      <section class="section container">
        <div class="section-head">
          <div>
            <h2 class="section-title">教程分类</h2>
            <p class="section-desc">按学习方向选择感兴趣的领域</p>
          </div>
          <NuxtLink to="/courses" class="section-more">查看全部课程 →</NuxtLink>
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
            <span class="category-count">{{ cat.course_count }} 门课程 →</span>
          </NuxtLink>
        </div>
      </section>

      <section v-if="pathsData?.items?.length" class="section container" style="padding-top: 0">
        <div class="section-head">
          <div>
            <h2 class="section-title">学习路径</h2>
            <p class="section-desc">按顺序学习一组课程，系统掌握一项技能</p>
          </div>
          <NuxtLink to="/paths" class="section-more">全部路径 →</NuxtLink>
        </div>
        <div class="path-grid">
          <NuxtLink v-for="path in pathsData.items" :key="path.id" :to="`/path/${path.slug}`" class="path-card">
            <div class="path-card-head">
              <span class="path-cover">{{ path.cover || '🧭' }}</span>
              <div>
                <h3 class="path-title">{{ path.title }}</h3>
                <div class="course-meta">
                  <span>{{ path.course_count }} 门课程</span>
                  <span>· {{ path.total_chapters }} 个章节</span>
                </div>
              </div>
            </div>
            <p class="path-summary">{{ path.summary }}</p>
            <span class="section-more">查看路径 →</span>
          </NuxtLink>
        </div>
      </section>

      <section class="section container" style="padding-top: 0">
        <div class="section-head">
          <div>
            <h2 class="section-title">推荐课程</h2>
            <p class="section-desc">从零开始的系统化学习路径</p>
          </div>
          <NuxtLink to="/courses" class="section-more">更多课程 →</NuxtLink>
        </div>
        <div v-if="data.courses.length" class="course-grid">
          <CourseCard v-for="course in data.courses" :key="course.id" :course="course" />
        </div>
        <StateBlock v-else type="empty" title="还没有课程" description="请先到后台同步或创建课程" />
      </section>
    </template>
  </div>
</template>
