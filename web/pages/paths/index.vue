<script setup lang="ts">
const { api } = useApi()
const { t } = useLocale()
const { data, pending, error, refresh } = await useAsyncData('learning-paths', () => api<any>('/paths'))

const levelText: Record<string, string> = { beginner: '入门', intermediate: '进阶', advanced: '高级' }

useSeo({
  title: '学习路径 - BaldSquad',
  description: '按顺序学习一组课程，循序渐进掌握完整技能体系。BaldSquad 提供前端工程师、Go 后端工程师等学习路径。',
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
      <StateBlock v-if="pending" type="loading" title="正在加载学习路径…" />
      <StateBlock v-else-if="error" type="error" title="学习路径加载失败" description="请稍后重试">
        <template #action>
          <button type="button" class="btn btn-outline" @click="refresh()">重新加载</button>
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
                <span>{{ path.course_count }} 门课程</span>
                <span>· {{ path.total_chapters }} 个章节</span>
              </div>
            </div>
          </div>
          <p class="path-summary">{{ path.summary }}</p>
          <div v-if="path.is_logged_in" class="path-progress">
            <div class="path-progress-meta">
              <span>学习进度</span>
              <span>{{ path.completed_chapters }} / {{ path.total_chapters }}（{{ path.progress_percent }}%）</span>
            </div>
            <div class="progress-track"><span :style="{ width: path.progress_percent + '%' }"></span></div>
          </div>
          <div class="path-card-foot">
            <span class="muted small">
              {{ path.is_logged_in && path.next_step ? `下一步：${path.next_step.chapter_title}` : '查看路径详情' }}
            </span>
            <span class="section-more">查看路径 →</span>
          </div>
        </NuxtLink>
      </div>

      <StateBlock v-else type="empty" icon="🧭" title="还没有学习路径" description="管理员可以在后台「学习路径」中创建" />
    </div>
  </div>
</template>
