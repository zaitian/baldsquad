<script setup lang="ts">
const route = useRoute()
const { api } = useApi()
const { pick } = useLocale()
const slug = computed(() => String(route.params.slug))

const { data: catData } = await useAsyncData('categories', () => api<any>('/categories'))
const category = computed(() => catData.value?.items?.find((c: any) => c.slug === slug.value))

const { data, error, pending, refresh } = await useAsyncData(
  () => `category-courses-${slug.value}`,
  () => api<any>('/courses', { query: { category: slug.value, page_size: 50 } })
)

if (catData.value && !category.value) {
  throw createError({ statusCode: 404, statusMessage: '分类不存在', fatal: true })
}

const config = useRuntimeConfig()
const siteUrl = computed(() => String(config.public.siteUrl || 'http://localhost:3000').replace(/\/+$/, ''))

useSeo({
  title: () => `${category.value?.name || pick('分类', 'Category')} - BaldSquad`,
  description: () => category.value?.description || pick(`BaldSquad ${category.value?.name || ''}分类下的全部课程`, `All courses in ${category.value?.name || ''} on BaldSquad`),
  path: () => `/category/${slug.value}`,
  jsonLd: () => {
    const c = category.value
    if (!c) return null
    return {
      '@context': 'https://schema.org',
      '@type': 'CollectionPage',
      name: `${c.name} - BaldSquad`,
      description: c.description || '',
      url: `${siteUrl.value}/category/${c.slug}`,
      isPartOf: { '@type': 'WebSite', name: 'BaldSquad', url: siteUrl.value }
    }
  }
})
</script>

<template>
  <div>
    <div class="page-head">
      <div class="container">
        <div class="breadcrumb">
          <NuxtLink to="/">{{ pick('首页', 'Home') }}</NuxtLink>
          <span>/</span>
          <NuxtLink to="/courses">{{ pick('全部课程', 'All Courses') }}</NuxtLink>
          <span>/</span>
          <span>{{ category?.name || slug }}</span>
        </div>
        <h1 class="page-title">{{ category?.icon }} {{ category?.name || slug }}</h1>
        <p class="page-desc">{{ category?.description || pick('该分类下的全部课程', 'All courses in this category') }}</p>
      </div>
    </div>

    <div class="container section">
      <StateBlock v-if="pending" type="loading" :title="pick('正在加载分类课程…', 'Loading category courses…')" />
      <StateBlock v-else-if="error" type="error" :title="pick('分类不存在或加载失败', 'Category not found or failed to load')" :description="pick('请稍后重试或返回全部课程', 'Please try again later or go back to all courses')">
        <template #action>
          <button type="button" class="btn btn-outline" @click="refresh()">{{ pick('重新加载', 'Reload') }}</button>
          <NuxtLink to="/courses" class="btn btn-primary">{{ pick('全部课程', 'All Courses') }}</NuxtLink>
        </template>
      </StateBlock>
      <div v-else-if="data?.items?.length" class="course-grid">
        <CourseCard v-for="course in data.items" :key="course.id" :course="course" />
      </div>
      <StateBlock v-else type="empty" :title="pick('该分类下暂无课程', 'No courses in this category yet')" :description="pick('去看看其他分类的课程吧', 'Check out courses in other categories')" />
    </div>
  </div>
</template>
