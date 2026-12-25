<script setup lang="ts">
const route = useRoute()
const { api } = useApi()
const { user } = useAuth()
const { pick } = useLocale()
const slug = computed(() => String(route.params.slug))

const { data, error, pending, refresh } = await useAsyncData(
  () => `path-${slug.value}-${user.value?.id || 0}`,
  () => api<any>(`/paths/${slug.value}`)
)

if (error.value) {
  throw pageError(error.value, pick('学习路径不存在或尚未发布', 'Learning path not found or not published'))
}

const path = computed(() => data.value?.path)
const levelText = computed<Record<string, string>>(() => ({
  beginner: pick('入门', 'Beginner'),
  intermediate: pick('进阶', 'Intermediate'),
  advanced: pick('高级', 'Advanced')
}))

const config = useRuntimeConfig()
const siteUrl = computed(() => String(config.public.siteUrl || 'http://localhost:3000').replace(/\/+$/, ''))

useSeo({
  title: () => `${path.value?.title || pick('学习路径', 'Learning Path')} - BaldSquad`,
  description: () => path.value?.summary || '',
  path: () => `/path/${slug.value}`,
  jsonLd: () => {
    const p = path.value
    if (!p) return null
    const url = `${siteUrl.value}/path/${p.slug}`
    return {
      '@context': 'https://schema.org',
      '@type': 'ItemList',
      name: p.title,
      description: p.summary || '',
      url,
      numberOfItems: p.courses?.length || 0,
      itemListElement: (p.courses || []).map((course: any, index: number) => ({
        '@type': 'ListItem',
        position: index + 1,
        name: course.title,
        url: `${siteUrl.value}/course/${course.slug}`
      }))
    }
  }
})
</script>

<template>
  <div>
    <div v-if="pending" class="container section">
      <StateBlock type="loading" :title="pick('正在加载学习路径…', 'Loading learning path…')" />
    </div>

    <div v-else-if="error" class="container section">
      <StateBlock type="error" icon="🧭" :title="pick('学习路径不存在或尚未发布', 'Learning path not found or not published')" :description="pick('去看看其他学习路径吧', 'Check out other learning paths')">
        <template #action>
          <button type="button" class="btn btn-outline" @click="refresh()">{{ pick('重新加载', 'Reload') }}</button>
          <NuxtLink to="/paths" class="btn btn-primary">{{ pick('返回学习路径', 'Back to learning paths') }}</NuxtLink>
        </template>
      </StateBlock>
    </div>

    <template v-else-if="path">
      <div class="course-banner">
        <div class="container">
          <div class="breadcrumb">
            <NuxtLink to="/">{{ pick('首页', 'Home') }}</NuxtLink>
            <span>/</span>
            <NuxtLink to="/paths">{{ pick('学习路径', 'Learning Paths') }}</NuxtLink>
            <span>/</span>
            <span>{{ path.title }}</span>
          </div>
          <div class="course-banner-inner">
            <div style="display: flex; gap: 20px; align-items: center">
              <div class="course-banner-icon">{{ path.cover || '🧭' }}</div>
              <div>
                <h1 class="course-banner-title">{{ path.title }}</h1>
                <p class="muted" style="margin: 0 0 10px">{{ path.summary }}</p>
                <div class="course-meta">
                  <span class="level-badge" :class="`level-${path.level}`">{{ levelText[path.level] || path.level }}</span>
                  <span>{{ pick(`${path.course_count} 门课程`, `${path.course_count} courses`) }}</span>
                  <span>· {{ pick(`${path.total_chapters} 个章节`, `${path.total_chapters} lessons`) }}</span>
                </div>
              </div>
            </div>
            <div style="display: flex; gap: 10px; flex-wrap: wrap">
              <NuxtLink
                v-if="path.next_step"
                :to="`/learn/${path.next_step.course_slug}/${path.next_step.chapter_slug}`"
                class="btn btn-primary"
              >
                {{ path.completed_chapters > 0 ? pick('继续学习', 'Continue learning') : pick('开始学习', 'Start learning') }}
              </NuxtLink>
              <NuxtLink v-else-if="path.courses?.length" :to="`/course/${path.courses[0].slug}`" class="btn btn-primary">
                {{ pick('查看第一门课程', 'View first course') }}
              </NuxtLink>
            </div>
          </div>

          <div v-if="path.is_logged_in" style="margin-top: 18px; max-width: 460px">
            <div style="display: flex; justify-content: space-between; font-size: 13px; color: var(--text-light); margin-bottom: 5px">
              <span>{{ pick('路径进度', 'Path progress') }}</span>
              <span>{{ path.completed_chapters }} / {{ path.total_chapters }}{{ pick(`（${path.progress_percent}%）`, ` (${path.progress_percent}%)`) }}</span>
            </div>
            <div class="progress-track"><span :style="{ width: path.progress_percent + '%' }"></span></div>
          </div>
          <p v-else class="muted small" style="margin-top: 14px">
            <NuxtLink :to="{ path: '/login', query: { redirect: route.fullPath } }" style="color: var(--primary)">{{ pick('登录', 'Sign in') }}</NuxtLink>
            {{ pick('后可以记录学习进度与获取下一步推荐', 'to track your progress and get next-step recommendations') }}
          </p>
        </div>
      </div>

      <div class="container section">
        <div class="section-head">
          <div>
            <h2 class="section-title">{{ pick('路径课程', 'Courses in this path') }}</h2>
            <p class="section-desc">{{ pick('按顺序完成课程，学习效果更好', 'Complete the courses in order for the best results') }}</p>
          </div>
        </div>

        <div v-if="path.courses.length" class="path-course-list">
          <div
            v-for="course in path.courses"
            :key="course.id"
            class="path-course-card"
            :class="{ completed: course.chapter_count > 0 && course.completed_count >= course.chapter_count }"
          >
            <div class="path-course-order">{{ course.order }}</div>
            <div class="path-course-main">
              <div class="path-course-title">
                <NuxtLink :to="`/course/${course.slug}`">{{ course.title }}</NuxtLink>
                <span v-if="course.chapter_count > 0 && course.completed_count >= course.chapter_count" class="chapter-status">
                  {{ pick('已完成 ✓', 'Completed ✓') }}
                </span>
              </div>
              <div class="muted small">{{ course.summary }}</div>
              <div v-if="path.is_logged_in" class="path-course-progress">
                <div class="progress-track"><span :style="{ width: course.progress_percent + '%' }"></span></div>
                <span class="muted small">{{ course.completed_count }} / {{ course.chapter_count }} {{ pick('章', 'lessons') }}</span>
              </div>
              <div v-else class="muted small">{{ pick(`${course.chapter_count} 个章节`, `${course.chapter_count} lessons`) }}</div>
            </div>
            <NuxtLink :to="`/course/${course.slug}`" class="btn btn-outline btn-sm">{{ pick('查看课程', 'View course') }}</NuxtLink>
          </div>
        </div>
        <StateBlock v-else type="empty" :title="pick('该路径还没有课程', 'No courses in this path yet')" :description="pick('管理员正在编排课程，敬请期待', 'Admins are arranging the courses — stay tuned')" />
      </div>
    </template>
  </div>
</template>
