<script setup lang="ts">
const route = useRoute()
const { api } = useApi()
const { user } = useAuth()
const slug = computed(() => String(route.params.slug))

const { data, error, pending, refresh } = await useAsyncData(
  () => `path-${slug.value}-${user.value?.id || 0}`,
  () => api<any>(`/paths/${slug.value}`)
)

if (error.value) {
  throw pageError(error.value, '学习路径不存在或尚未发布')
}

const path = computed(() => data.value?.path)
const levelText: Record<string, string> = { beginner: '入门', intermediate: '进阶', advanced: '高级' }

const config = useRuntimeConfig()
const siteUrl = computed(() => String(config.public.siteUrl || 'http://localhost:3000').replace(/\/+$/, ''))

useSeo({
  title: () => `${path.value?.title || '学习路径'} - BaldSquad`,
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
      <StateBlock type="loading" title="正在加载学习路径…" />
    </div>

    <div v-else-if="error" class="container section">
      <StateBlock type="error" icon="🧭" title="学习路径不存在或尚未发布" description="去看看其他学习路径吧">
        <template #action>
          <button type="button" class="btn btn-outline" @click="refresh()">重新加载</button>
          <NuxtLink to="/paths" class="btn btn-primary">返回学习路径</NuxtLink>
        </template>
      </StateBlock>
    </div>

    <template v-else-if="path">
      <div class="course-banner">
        <div class="container">
          <div class="breadcrumb">
            <NuxtLink to="/">首页</NuxtLink>
            <span>/</span>
            <NuxtLink to="/paths">学习路径</NuxtLink>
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
                  <span>{{ path.course_count }} 门课程</span>
                  <span>· {{ path.total_chapters }} 个章节</span>
                </div>
              </div>
            </div>
            <div style="display: flex; gap: 10px; flex-wrap: wrap">
              <NuxtLink
                v-if="path.next_step"
                :to="`/learn/${path.next_step.course_slug}/${path.next_step.chapter_slug}`"
                class="btn btn-primary"
              >
                {{ path.completed_chapters > 0 ? '继续学习' : '开始学习' }}
              </NuxtLink>
              <NuxtLink v-else-if="path.courses?.length" :to="`/course/${path.courses[0].slug}`" class="btn btn-primary">
                查看第一门课程
              </NuxtLink>
            </div>
          </div>

          <div v-if="path.is_logged_in" style="margin-top: 18px; max-width: 460px">
            <div style="display: flex; justify-content: space-between; font-size: 13px; color: var(--text-light); margin-bottom: 5px">
              <span>路径进度</span>
              <span>{{ path.completed_chapters }} / {{ path.total_chapters }}（{{ path.progress_percent }}%）</span>
            </div>
            <div class="progress-track"><span :style="{ width: path.progress_percent + '%' }"></span></div>
          </div>
          <p v-else class="muted small" style="margin-top: 14px">
            <NuxtLink :to="{ path: '/login', query: { redirect: route.fullPath } }" style="color: var(--primary)">登录</NuxtLink>
            后可以记录学习进度与获取下一步推荐
          </p>
        </div>
      </div>

      <div class="container section">
        <div class="section-head">
          <div>
            <h2 class="section-title">路径课程</h2>
            <p class="section-desc">按顺序完成课程，学习效果更好</p>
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
                  已完成 ✓
                </span>
              </div>
              <div class="muted small">{{ course.summary }}</div>
              <div v-if="path.is_logged_in" class="path-course-progress">
                <div class="progress-track"><span :style="{ width: course.progress_percent + '%' }"></span></div>
                <span class="muted small">{{ course.completed_count }} / {{ course.chapter_count }} 章</span>
              </div>
              <div v-else class="muted small">{{ course.chapter_count }} 个章节</div>
            </div>
            <NuxtLink :to="`/course/${course.slug}`" class="btn btn-outline btn-sm">查看课程</NuxtLink>
          </div>
        </div>
        <StateBlock v-else type="empty" title="该路径还没有课程" description="管理员正在编排课程，敬请期待" />
      </div>
    </template>
  </div>
</template>
