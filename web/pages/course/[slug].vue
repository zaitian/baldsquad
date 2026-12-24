<script setup lang="ts">
const route = useRoute()
const { api } = useApi()
const { user } = useAuth()
const slug = computed(() => String(route.params.slug))

const { data, error, pending, refresh } = await useAsyncData(
  () => `course-${slug.value}`,
  () => api<any>(`/courses/${slug.value}`)
)

if (error.value) {
  throw pageError(error.value, '课程不存在或尚未发布')
}

const course = computed(() => data.value?.course)
const coverIsImage = computed(() => /^https?:\/\//.test(course.value?.cover || ''))
const chapters = computed<any[]>(() => data.value?.chapters || [])
const completedCount = computed(() => data.value?.completed_count ?? 0)
const progressPercent = computed(() => {
  if (!chapters.value.length) return 0
  return Math.round((completedCount.value / chapters.value.length) * 100)
})

const levelText: Record<string, string> = { beginner: '入门', intermediate: '进阶', advanced: '高级' }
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
    message.value = getErrorMessage(err, '操作失败')
  } finally {
    favoriting.value = false
  }
}

const config = useRuntimeConfig()
const siteUrl = computed(() => String(config.public.siteUrl || 'http://localhost:3000').replace(/\/+$/, ''))

useSeo({
  title: () => `${course.value?.title || '课程详情'} - BaldSquad`,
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
        educationalLevel: courseLevelLabel(c.level),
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
          { name: '首页', path: '/' },
          { name: c.category?.name || '分类', path: `/category/${c.category?.slug || ''}` },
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
      <StateBlock type="loading" title="正在加载课程…" />
    </div>

    <div v-else-if="error" class="container section">
      <StateBlock type="error" icon="📭" title="课程不存在或尚未发布" description="该课程可能已下线，去看看其他课程吧">
        <template #action>
          <NuxtLink to="/courses" class="btn btn-outline">返回全部课程</NuxtLink>
        </template>
      </StateBlock>
    </div>

    <template v-else-if="course">
      <div class="course-banner">
        <div class="container">
          <div class="breadcrumb">
            <NuxtLink to="/">首页</NuxtLink>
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
                  <span>{{ course.chapter_count }} 个章节</span>
                  <span v-for="tag in course.tags" :key="tag" class="tag">{{ tag }}</span>
                </div>
              </div>
            </div>
            <div style="display: flex; gap: 10px; flex-wrap: wrap">
              <button class="btn btn-outline" :disabled="favoriting" @click="toggleFavorite">
                {{ data?.is_favorite ? '★ 已收藏' : '☆ 收藏课程' }}
              </button>
              <NuxtLink v-if="chapters.length" :to="`/learn/${course.slug}/${chapters[0].slug}`" class="btn btn-primary">
                {{ completedCount > 0 ? '继续学习' : '开始学习' }}
              </NuxtLink>
            </div>
          </div>

          <div v-if="user" style="margin-top: 18px; max-width: 420px">
            <div style="display: flex; justify-content: space-between; font-size: 13px; color: var(--text-light); margin-bottom: 5px">
              <span>学习进度</span>
              <span>{{ completedCount }} / {{ chapters.length }}（{{ progressPercent }}%）</span>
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
            <h2 class="section-title">课程目录</h2>
            <p class="section-desc">共 {{ chapters.length }} 个章节，按顺序学习效果更好</p>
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
            <span v-if="ch.completed" class="chapter-status">已完成</span>
            <span v-else class="muted small">开始学习 →</span>
          </NuxtLink>
        </div>
        <StateBlock v-else type="empty" title="该课程还没有章节" description="老师正在准备内容，敬请期待" />
      </div>
    </template>
  </div>
</template>
