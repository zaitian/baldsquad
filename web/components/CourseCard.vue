<script setup lang="ts">
const props = defineProps<{
  course: {
    id: number
    title: string
    slug: string
    summary: string
    cover?: string
    level: string
    tags?: string[]
    chapter_count: number
    category?: { name?: string; slug?: string; icon?: string }
  }
}>()

const levelText: Record<string, string> = {
  beginner: '入门',
  intermediate: '进阶',
  advanced: '高级'
}

const coverIsImage = computed(() => !!props.course.cover && /^https?:\/\//.test(props.course.cover))
const imageFailed = ref(false)
const coverEmoji = computed(() => {
  if (props.course.cover && !coverIsImage.value) return props.course.cover
  return props.course.category?.icon || '📘'
})
</script>

<template>
  <NuxtLink :to="`/course/${course.slug}`" class="course-card">
    <div class="course-cover">
      <img
        v-if="coverIsImage && !imageFailed"
        :src="course.cover"
        :alt="course.title"
        class="course-cover-img"
        loading="lazy"
        @error="imageFailed = true"
      />
      <span v-else>{{ coverEmoji }}</span>
    </div>
    <div class="course-body">
      <h3 class="course-title">{{ course.title }}</h3>
      <p class="course-summary">{{ course.summary }}</p>
      <div class="course-meta">
        <span class="level-badge" :class="`level-${course.level}`">{{ levelText[course.level] || course.level }}</span>
        <span>{{ course.chapter_count }} 章节</span>
        <span v-if="course.category?.name">· {{ course.category.name }}</span>
      </div>
      <div v-if="course.tags?.length" class="course-meta mt-2">
        <span v-for="tag in course.tags.slice(0, 3)" :key="tag" class="tag">{{ tag }}</span>
      </div>
    </div>
  </NuxtLink>
</template>
