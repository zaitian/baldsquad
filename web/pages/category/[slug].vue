<script setup lang="ts">
const route = useRoute()
const { api } = useApi()
const slug = computed(() => String(route.params.slug))

const { data: catData } = await useAsyncData('categories', () => api<any>('/categories'))
const category = computed(() => catData.value?.items?.find((c: any) => c.slug === slug.value))

const { data, error } = await useAsyncData(
  () => `category-courses-${slug.value}`,
  () => api<any>('/courses', { query: { category: slug.value, page_size: 50 } })
)

useHead({
  title: () => `${category.value?.name || '分类'} - BaldSquad`
})
</script>

<template>
  <div>
    <div class="page-head">
      <div class="container">
        <div class="breadcrumb">
          <NuxtLink to="/">首页</NuxtLink>
          <span>/</span>
          <NuxtLink to="/courses">全部课程</NuxtLink>
          <span>/</span>
          <span>{{ category?.name || slug }}</span>
        </div>
        <h1 class="page-title">{{ category?.icon }} {{ category?.name || slug }}</h1>
        <p class="page-desc">{{ category?.description || '该分类下的全部课程' }}</p>
      </div>
    </div>

    <div class="container section">
      <div v-if="error" class="empty-state">分类不存在或加载失败</div>
      <div v-else-if="data?.items?.length" class="course-grid">
        <CourseCard v-for="course in data.items" :key="course.id" :course="course" />
      </div>
      <div v-else class="empty-state">
        <div class="icon">📭</div>
        <div>该分类下暂无课程</div>
      </div>
    </div>
  </div>
</template>
