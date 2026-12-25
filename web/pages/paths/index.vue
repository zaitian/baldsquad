<script setup lang="ts">
const { api } = useApi()
const { t, pick } = useLocale()
const { data, pending, error, refresh } = await useAsyncData('learning-paths', () => api<any>('/paths'))

const levelText = computed<Record<string, string>>(() => ({
  beginner: pick('入门', 'Beginner'),
  intermediate: pick('进阶', 'Intermediate'),
  advanced: pick('高级', 'Advanced')
}))

useSeo({
  title: () => `${pick('学习路径', 'Learning Paths')} - BaldSquad`,
  description: () => pick('按顺序学习一组课程，循序渐进掌握完整技能体系。BaldSquad 提供前端工程师、Go 后端工程师等学习路径。', 'Follow curated course sequences to master a complete skill set step by step.'),
  path: '/paths'
})
</script>

<template>
  <div>
    <div class="page-head">
      <div class="container">
        <h1 class="page-title">{{ t('paths.title') }}</h1>
        <p class="page-desc">{{ t('paths.desc') }}</p>
      </div>
    </div>

    <div class="container section">
      <StateBlock v-if="pending" type="loading" :title="pick('正在加载学习路径…', 'Loading learning paths…')" />
      <StateBlock v-else-if="error" type="error" :title="pick('学习路径加载失败', 'Failed to load learning paths')" :description="pick('请稍后重试', 'Please try again later')">
        <template #action>
          <button type="button" class="btn btn-outline" @click="refresh()">{{ pick('重新加载', 'Reload') }}</button>
        </template>
      </StateBlock>

      <div v-else-if="data?.items?.length" class="path-grid">
        <NuxtLink v-for="path in data.items" :key="path.id" :to="`/path/${path.slug}`" class="path-card">
          <div class="path-card-head">
            <span class="path-cover">{{ path.cover || '🧭' }}</span>
            <div>
              <h2 class="path-title">{{ path.title }}</h2>
              <div class="course-meta">
                <span class="level-badge" :class="`level-${path.level}`">{{ levelText[path.level] || path.level }}</span>
                <span>{{ pick(`${path.course_count} 门课程`, `${path.course_count} courses`) }}</span>
                <span>· {{ pick(`${path.total_chapters} 个章节`, `${path.total_chapters} lessons`) }}</span>
              </div>
            </div>
          </div>
          <p class="path-summary">{{ path.summary }}</p>
          <div v-if="path.is_logged_in" class="path-progress">
            <div class="path-progress-meta">
              <span>{{ pick('学习进度', 'Progress') }}</span>
              <span>{{ path.completed_chapters }} / {{ path.total_chapters }}{{ pick(`（${path.progress_percent}%）`, ` (${path.progress_percent}%)`) }}</span>
            </div>
            <div class="progress-track"><span :style="{ width: path.progress_percent + '%' }"></span></div>
          </div>
          <div class="path-card-foot">
            <span class="muted small">
              {{ path.is_logged_in && path.next_step ? pick(`下一步：${path.next_step.chapter_title}`, `Next: ${path.next_step.chapter_title}`) : pick('查看路径详情', 'View path details') }}
            </span>
            <span class="section-more">{{ pick('查看路径 →', 'View path →') }}</span>
          </div>
        </NuxtLink>
      </div>

      <StateBlock v-else type="empty" icon="🧭" :title="pick('还没有学习路径', 'No learning paths yet')" :description="pick('管理员可以在后台「学习路径」中创建', 'Admins can create paths in Admin → Learning Paths')" />
    </div>
  </div>
</template>
