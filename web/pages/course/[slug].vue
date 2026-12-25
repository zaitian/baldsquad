<script setup lang="ts">
const route = useRoute()
const { api } = useApi()
const { user } = useAuth()
const { pick, locale } = useLocale()
const slug = computed(() => String(route.params.slug))

const { data, error, pending, refresh } = await useAsyncData(
  () => `course-${slug.value}`,
  () => api<any>(`/courses/${slug.value}`)
)

if (error.value) {
  throw pageError(error.value, pick('课程不存在或尚未发布', 'Course not found or not published'))
}

const course = computed(() => data.value?.course)
const coverIsImage = computed(() => /^https?:\/\//.test(course.value?.cover || ''))
const chapters = computed<any[]>(() => data.value?.chapters || [])
const completedCount = computed(() => data.value?.completed_count ?? 0)
const progressPercent = computed(() => {
  if (!chapters.value.length) return 0
  return Math.round((completedCount.value / chapters.value.length) * 100)
})

const levelText = computed<Record<string, string>>(() => ({
  beginner: pick('入门', 'Beginner'),
  intermediate: pick('进阶', 'Intermediate'),
  advanced: pick('高级', 'Advanced')
}))
const favoriting = ref(false)
const message = ref('')

async function toggleFavorite() {
  if (!user.value) {
    navigateTo({ path: '/login', query: { redirect: route.fullPath } })
    return
  }
  favoriting.value = true
  try {
    const res = await api<any>(`/courses/${course.value.id}/favorite`, { method: 'POST' })
    data.value.is_favorite = res.favorite
  } catch (err) {
    message.value = getErrorMessage(err, pick('操作失败', 'Operation failed'))
  } finally {
    favoriting.value = false
  }
}

const config = useRuntimeConfig()
const siteUrl = computed(() => String(config.public.siteUrl || 'http://localhost:3000').replace(/\/+$/, ''))

useSeo({
  title: () => `${course.value?.title || pick('课程详情', 'Course Details')} - BaldSquad`,
  description: () => course.value?.summary || '',
  path: () => `/course/${slug.value}`,
  type: 'course',
  image: () => (/^https?:\/\//.test(course.value?.cover || '') ? course.value.cover : undefined),
  jsonLd: () => {
    const c = course.value
    if (!c) return null
    const url = `${siteUrl.value}/course/${c.slug}`
    const image = /^https?:\/\//.test(c.cover || '') ? c.cover : `${siteUrl.value}/og-default.png`
    return [
      {
        '@context': 'https://schema.org',
        '@type': 'Course',
        name: c.title,
        description: c.summary || '',
        url,
        image,
        inLanguage: 'zh-CN',
        educationalLevel: courseLevelLabel(c.level, locale.value),
        provider: {
          '@type': 'Organization',
          name: 'BaldSquad',
          sameAs: siteUrl.value
        },
        hasCourseInstance: {
          '@type': 'CourseInstance',
          courseMode: 'online',
          courseWorkload: `PT${Math.max(c.chapter_count || 1, 1)}H`
        }
      },
      buildBreadcrumbJsonLd(
        [
          { name: pick('首页', 'Home'), path: '/' },
          { name: c.category?.name || pick('分类', 'Category'), path: `/category/${c.category?.slug || ''}` },
          { name: c.title, path: `/course/${c.slug}` }
        ],
        siteUrl.value
      )
    ]
  }
})
</script>

<template>
  <div>
    <div v-if="pending" class="container section">
      <StateBlock type="loading" :title="pick('正在加载课程…', 'Loading course…')" />
    </div>

    <div v-else-if="error" class="container section">
      <StateBlock type="error" icon="📭" :title="pick('课程不存在或尚未发布', 'Course not found or not published')" :description="pick('该课程可能已下线，去看看其他课程吧', 'This course may have been taken offline. Check out other courses.')">
        <template #action>
          <NuxtLink to="/courses" class="btn btn-outline">{{ pick('返回全部课程', 'Back to all courses') }}</NuxtLink>
        </template>
      </StateBlock>
    </div>

    <template v-else-if="course">
      <div class="course-banner">
        <div class="container">
          <div class="breadcrumb">
            <NuxtLink to="/">{{ pick('首页', 'Home') }}</NuxtLink>
            <span>/</span>
            <NuxtLink :to="`/category/${course.category.slug}`">{{ course.category.name }}</NuxtLink>
            <span>/</span>
            <span>{{ course.title }}</span>
          </div>
          <div class="course-banner-inner">
            <div style="display: flex; gap: 20px; align-items: center">
              <div class="course-banner-icon">
                <img v-if="coverIsImage" :src="course.cover" :alt="course.title" class="course-banner-img" />
                <span v-else>{{ course.cover || course.category.icon || '📘' }}</span>
              </div>
              <div>
                <h1 class="course-banner-title">{{ course.title }}</h1>
                <p class="muted" style="margin: 0 0 10px">{{ course.summary }}</p>
                <div class="course-meta">
                  <span class="level-badge" :class="`level-${course.level}`">{{ levelText[course.level] || course.level }}</span>
                  <span>{{ pick(`${course.chapter_count} 个章节`, `${course.chapter_count} lessons`) }}</span>
                  <span v-for="tag in course.tags" :key="tag" class="tag">{{ tag }}</span>
                </div>
              </div>
            </div>
            <div style="display: flex; gap: 10px; flex-wrap: wrap">
              <button class="btn btn-outline" :disabled="favoriting" @click="toggleFavorite">
                {{ data?.is_favorite ? pick('★ 已收藏', '★ Saved') : pick('☆ 收藏课程', '☆ Save course') }}
              </button>
              <NuxtLink v-if="chapters.length" :to="`/learn/${course.slug}/${chapters[0].slug}`" class="btn btn-primary">
                {{ completedCount > 0 ? pick('继续学习', 'Continue learning') : pick('开始学习', 'Start learning') }}
              </NuxtLink>
            </div>
          </div>

          <div v-if="user" style="margin-top: 18px; max-width: 420px">
            <div style="display: flex; justify-content: space-between; font-size: 13px; color: var(--text-light); margin-bottom: 5px">
              <span>{{ pick('学习进度', 'Progress') }}</span>
              <span>{{ completedCount }} / {{ chapters.length }}{{ pick(`（${progressPercent}%）`, ` (${progressPercent}%)`) }}</span>
            </div>
            <div style="height: 7px; background: #e2e8f0; border-radius: 4px; overflow: hidden">
              <div :style="{ width: progressPercent + '%', height: '100%', background: 'var(--primary)', transition: 'width .3s ease' }"></div>
            </div>
          </div>
          <p v-if="message" class="form-error mt-2">{{ message }}</p>
        </div>
      </div>

      <div class="container section">
        <div class="section-head">
          <div>
            <h2 class="section-title">{{ pick('课程目录', 'Course Contents') }}</h2>
            <p class="section-desc">{{ pick(`共 ${chapters.length} 个章节，按顺序学习效果更好`, `${chapters.length} lessons — learning in order works best`) }}</p>
          </div>
        </div>

        <div v-if="chapters.length" class="chapter-list">
          <NuxtLink
            v-for="(ch, index) in chapters"
            :key="ch.id"
            :to="`/learn/${course.slug}/${ch.slug}`"
            class="chapter-row"
            :class="{ completed: ch.completed }"
          >
            <span class="chapter-index">{{ ch.completed ? '✓' : index + 1 }}</span>
            <div class="chapter-row-main">
              <div class="chapter-row-title">{{ ch.title }}</div>
              <div class="chapter-row-summary">{{ ch.summary }}</div>
            </div>
            <span v-if="ch.completed" class="chapter-status">{{ pick('已完成', 'Completed') }}</span>
            <span v-else class="muted small">{{ pick('开始学习 →', 'Start →') }}</span>
          </NuxtLink>
        </div>
        <StateBlock v-else type="empty" :title="pick('该课程还没有章节', 'No lessons yet')" :description="pick('老师正在准备内容，敬请期待', 'Content is being prepared — stay tuned')" />
      </div>
    </template>
  </div>
</template>
