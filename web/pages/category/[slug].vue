<script setup lang="ts">
const route = useRoute()
const { api } = useApi()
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
  title: () => `${category.value?.name || '分类'} - BaldSquad`,
  description: () => category.value?.description || `BaldSquad ${category.value?.name || ''}分类下的全部课程`,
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
      <StateBlock v-if="pending" type="loading" title="正在加载分类课程…" />
      <StateBlock v-else-if="error" type="error" title="分类不存在或加载失败" description="请稍后重试或返回全部课程">
        <template #action>
          <button type="button" class="btn btn-outline" @click="refresh()">重新加载</button>
          <NuxtLink to="/courses" class="btn btn-primary">全部课程</NuxtLink>
        </template>
      </StateBlock>
      <div v-else-if="data?.items?.length" class="course-grid">
        <CourseCard v-for="course in data.items" :key="course.id" :course="course" />
      </div>
      <StateBlock v-else type="empty" title="该分类下暂无课程" description="去看看其他分类的课程吧" />
    </div>
  </div>
</template>
