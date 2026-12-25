<script setup lang="ts">
const route = useRoute()
const { api } = useApi()
const { user } = useAuth()
const { render } = useMarkdown()
const { t, pick, locale } = useLocale()
const { getVisitorId, trackDwell } = useAnalytics()

const courseSlug = computed(() => String(route.params.course))
const chapterSlug = computed(() => String(route.params.chapter))

const { data, error, refresh } = await useAsyncData(
  () => `learn-${courseSlug.value}-${chapterSlug.value}-${user.value?.id || 0}`,
  () => api<any>(`/courses/${courseSlug.value}/chapters/${chapterSlug.value}`)
)

if (error.value) {
  throw pageError(error.value, pick('章节不存在或尚未发布', 'Chapter not found or not published'))
}

const course = computed(() => data.value?.course)
const chapter = computed(() => data.value?.chapter)
const state = computed(() => data.value?.state || { completed: false, favorite: false, note: '' })
const rendered = computed(() => render(chapter.value?.content || ''))
const updatingProgress = ref(false)
const updatingFavorite = ref(false)
const sidebarOpen = ref(false)

const currentIndex = computed(() => {
  const list = data.value?.chapters || []
  return list.findIndex((c: any) => c.id === chapter.value?.id) + 1
})

watch(() => route.fullPath, () => {
  sidebarOpen.value = false
})

const dwell = { chapterId: 0, startedAt: 0 }

function beginDwell() {
  if (!import.meta.client) return
  const id = chapter.value?.id
  if (!id) return
  dwell.chapterId = id
  dwell.startedAt = Date.now()
}

function flushDwell() {
  if (!import.meta.client || !dwell.startedAt || !dwell.chapterId) return
  const elapsed = Date.now() - dwell.startedAt
  dwell.startedAt = 0
  if (elapsed >= 1000) trackDwell(dwell.chapterId, elapsed)
}

function handleVisibilityChange() {
  if (document.visibilityState === 'hidden') flushDwell()
  else beginDwell()
}

onMounted(() => {
  beginDwell()
  document.addEventListener('visibilitychange', handleVisibilityChange)
  window.addEventListener('pagehide', flushDwell)
})

onBeforeUnmount(() => {
  flushDwell()
  document.removeEventListener('visibilitychange', handleVisibilityChange)
  window.removeEventListener('pagehide', flushDwell)
})

watch(
  () => chapter.value?.id,
  () => {
    flushDwell()
    beginDwell()
    if (import.meta.client) window.scrollTo({ top: 0 })
  }
)

function formatDate(value: string) {
  if (!value) return ''
  return new Date(value).toLocaleDateString(locale.value === 'en' ? 'en-US' : 'zh-CN')
}

async function toggleProgress() {
  if (!user.value) {
    navigateTo({ path: '/login', query: { redirect: route.fullPath } })
    return
  }
  const next = !state.value.completed
  updatingProgress.value = true
  try {
    await api(`/chapters/${chapter.value.id}/progress`, { method: 'POST', body: { completed: next } })
    data.value.state.completed = next
    const item = data.value.chapters.find((c: any) => c.id === chapter.value.id)
    if (item) item.completed = next
  } catch (err) {
    window.alert(getErrorMessage(err, pick('保存学习进度失败', 'Failed to save learning progress')))
  } finally {
    updatingProgress.value = false
  }
}

async function toggleFavorite() {
  if (!user.value) {
    navigateTo({ path: '/login', query: { redirect: route.fullPath } })
    return
  }
  updatingFavorite.value = true
  try {
    const res = await api<any>(`/courses/${course.value.id}/favorite`, { method: 'POST' })
    data.value.state.favorite = res.favorite
  } catch (err) {
    window.alert(getErrorMessage(err, pick('操作失败', 'Operation failed')))
  } finally {
    updatingFavorite.value = false
  }
}

const languageAlias: Record<string, string> = {
  js: 'javascript',
  ts: 'javascript',
  py: 'python',
  golang: 'go',
  'c++': 'cpp',
  rb: 'ruby',
  rs: 'rust',
  kt: 'kotlin',
  kts: 'kotlin',
  cs: 'csharp',
  'c#': 'csharp'
}

async function runCode(block: HTMLElement, code: string, button: HTMLElement) {
  const output = block.querySelector('.code-output') as HTMLElement | null
  if (!output) return
  const rawLang = (block.dataset.lang || 'javascript').toLowerCase()
  const language = languageAlias[rawLang] || rawLang
  output.hidden = false
  output.classList.remove('error')
  output.textContent = pick('正在运行…', 'Running…')
  button.setAttribute('disabled', 'true')
  button.textContent = pick('运行中…', 'Running…')
  try {
    const res = await api<any>('/run', { method: 'POST', body: { language, code, visitor_id: getVisitorId() } })
    const statusText = res.status === 'success'
      ? pick('✓ 运行成功', '✓ Success')
      : res.status === 'timeout'
        ? pick('⏱ 运行超时', '⏱ Timed out')
        : pick('✗ 运行出错', '✗ Runtime error')
    output.replaceChildren()
    const meta = document.createElement('span')
    meta.className = 'run-meta'
    meta.textContent = `${statusText} · ${res.duration_ms} ms`
    const body = document.createElement('span')
    body.textContent = [res.stdout, res.stderr].filter(Boolean).join('\n') || pick('(无输出)', '(no output)')
    output.append(meta, body)
    if (res.status !== 'success') output.classList.add('error')
  } catch (err) {
    output.classList.add('error')
    output.textContent = getErrorMessage(err, pick('运行失败', 'Run failed'))
  } finally {
    button.removeAttribute('disabled')
    button.textContent = pick('▶ 运行', '▶ Run')
  }
}

async function handleContentClick(event: MouseEvent) {
  const target = (event.target as HTMLElement).closest('[data-action]') as HTMLElement | null
  if (!target) return
  const block = target.closest('.code-block') as HTMLElement | null
  if (!block) return
  const code = (block.querySelector('pre > code') as HTMLElement | null)?.textContent || ''
  const action = target.dataset.action
  if (action === 'copy') {
    try {
      await navigator.clipboard.writeText(code)
      target.textContent = pick('已复制', 'Copied')
      setTimeout(() => { target.textContent = pick('复制', 'Copy') }, 1500)
    } catch {
      target.textContent = pick('复制失败', 'Copy failed')
    }
  } else if (action === 'run') {
    await runCode(block, code, target)
  }
}

const config = useRuntimeConfig()
const siteUrl = computed(() => String(config.public.siteUrl || 'http://localhost:3000').replace(/\/+$/, ''))

useSeo({
  title: () => `${chapter.value?.title || pick('学习', 'Learn')} - ${course.value?.title || ''} | BaldSquad`,
  description: () => chapter.value?.summary || course.value?.summary || '',
  path: () => `/learn/${courseSlug.value}/${chapterSlug.value}`,
  type: 'article',
  image: () => (/^https?:\/\//.test(course.value?.cover || '') ? course.value.cover : undefined),
  jsonLd: () => {
    const c = course.value
    const ch = chapter.value
    if (!c || !ch) return null
    const url = `${siteUrl.value}/learn/${c.slug}/${ch.slug}`
    const image = /^https?:\/\//.test(c.cover || '') ? c.cover : `${siteUrl.value}/og-default.png`
    const modified = ch.updated_at ? new Date(ch.updated_at).toISOString() : undefined
    return [
      {
        '@context': 'https://schema.org',
        '@type': 'Article',
        headline: ch.title,
        description: ch.summary || c.summary || '',
        url,
        mainEntityOfPage: { '@type': 'WebPage', '@id': url },
        datePublished: modified,
        dateModified: modified,
        inLanguage: 'zh-CN',
        image,
        author: { '@type': 'Organization', name: 'BaldSquad', url: siteUrl.value },
        publisher: {
          '@type': 'Organization',
          name: 'BaldSquad',
          logo: { '@type': 'ImageObject', url: `${siteUrl.value}/favicon.svg` }
        },
        isPartOf: {
          '@type': 'Course',
          name: c.title,
          url: `${siteUrl.value}/course/${c.slug}`
        }
      },
      buildBreadcrumbJsonLd(
        [
          { name: pick('首页', 'Home'), path: '/' },
          { name: c.title, path: `/course/${c.slug}` },
          { name: ch.title, path: `/learn/${c.slug}/${ch.slug}` }
        ],
        siteUrl.value
      )
    ]
  }
})
</script>

<template>
  <div>
    <div v-if="error" class="container section">
      <StateBlock type="error" icon="📭" :title="pick('章节不存在或尚未发布', 'Chapter not found or not published')" :description="pick('该章节可能已下线，去看看其他章节吧', 'This chapter may have been taken offline. Check out other chapters.')">
        <template #action>
          <NuxtLink to="/courses" class="btn btn-outline">{{ pick('返回全部课程', 'Back to all courses') }}</NuxtLink>
        </template>
      </StateBlock>
    </div>

    <div v-else-if="data" class="container learn-wrap">
      <div class="learn-mobile-bar">
        <button type="button" class="btn btn-outline btn-sm" @click="sidebarOpen = true">☰ {{ t('learn.toc') }}</button>
        <span class="muted small">{{ pick(`第 ${currentIndex} / ${data.chapters.length} 节`, `Lesson ${currentIndex} / ${data.chapters.length}`) }}</span>
      </div>
      <div v-if="sidebarOpen" class="learn-drawer-mask" @click="sidebarOpen = false"></div>
      <aside class="learn-sidebar" :class="{ open: sidebarOpen }">
        <div class="drawer-head">
          <span>{{ t('learn.toc') }}</span>
          <button type="button" class="btn btn-ghost btn-sm" :aria-label="pick('关闭课程目录', 'Close course contents')" @click="sidebarOpen = false">✕</button>
        </div>
        <div class="side-card">
          <NuxtLink :to="`/course/${course.slug}`" class="side-course-title">📚 {{ course.title }}</NuxtLink>
          <div class="chapter-nav">
            <NuxtLink
              v-for="(ch, idx) in data.chapters"
              :key="ch.id"
              :to="`/learn/${course.slug}/${ch.slug}`"
              class="chapter-link"
              :class="{ active: ch.slug === chapter.slug, done: ch.completed }"
            >
              <span class="chapter-dot">{{ ch.completed ? '✓' : idx + 1 }}</span>
              <span>{{ ch.title }}</span>
            </NuxtLink>
          </div>
        </div>
      </aside>

      <div class="learn-main">
        <article class="lesson-card">
          <div class="lesson-head">
            <div class="breadcrumb">
              <NuxtLink to="/">{{ pick('首页', 'Home') }}</NuxtLink>
              <span>/</span>
              <NuxtLink :to="`/course/${course.slug}`">{{ course.title }}</NuxtLink>
              <span>/</span>
              <span>{{ chapter.title }}</span>
            </div>
            <h1 class="lesson-title">{{ chapter.title }}</h1>
            <div class="lesson-meta">
              <span>{{ course.category.icon }} {{ course.category.name }}</span>
              <span>·</span>
              <span>{{ pick(`更新于 ${formatDate(chapter.updated_at)}`, `Updated ${formatDate(chapter.updated_at)}`) }}</span>
            </div>
            <div v-if="data.path_positions?.length" class="lesson-paths">
              <NuxtLink
                v-for="pos in data.path_positions"
                :key="pos.id"
                :to="`/path/${pos.slug}`"
                class="lesson-path-chip"
              >
                🧭 {{ pick(`学习路径：${pos.title} · 第 ${pos.chapter_index} / ${pos.chapter_total} 章`, `Learning path: ${pos.title} · Lesson ${pos.chapter_index} / ${pos.chapter_total}`) }}
              </NuxtLink>
            </div>
            <div class="lesson-actions">
              <button
                class="btn"
                :class="state.completed ? 'btn-success' : 'btn-primary'"
                :disabled="updatingProgress"
                @click="toggleProgress"
              >
                {{ state.completed ? t('learn.completed') : t('learn.complete') }}
              </button>
              <button class="btn btn-outline" :disabled="updatingFavorite" @click="toggleFavorite">
                {{ state.favorite ? pick('★ 已收藏课程', '★ Saved') : pick('☆ 收藏课程', '☆ Save course') }}
              </button>
            </div>
          </div>

          <div class="markdown-body" v-html="rendered.html" @click="handleContentClick"></div>
        </article>

        <div class="learn-pager">
          <NuxtLink v-if="data.prev" :to="`/learn/${course.slug}/${data.prev.slug}`" class="pager-card">
            <div class="pager-label">← {{ pick('上一节', 'Previous lesson') }}</div>
            <div class="pager-title">{{ data.prev.title }}</div>
          </NuxtLink>
          <div v-else></div>
          <NuxtLink v-if="data.next" :to="`/learn/${course.slug}/${data.next.slug}`" class="pager-card next">
            <div class="pager-label">{{ pick('下一节', 'Next lesson') }} →</div>
            <div class="pager-title">{{ data.next.title }}</div>
          </NuxtLink>
        </div>

        <QuizPanel
          v-if="data.quizzes.length"
          :key="`quiz-${chapter.id}`"
          :quizzes="data.quizzes"
          :chapter-id="chapter.id"
          :stats="data.quiz_stats"
        />

        <NotePanel v-if="user" :key="`note-${chapter.id}-${user.id}`" :chapter-id="chapter.id" :initial="state.note" />
        <div v-else class="panel">
          <div class="panel-head"><span>📝 {{ pick('我的笔记', 'My Notes') }}</span></div>
          <div class="panel-body">
            <NuxtLink :to="{ path: '/login', query: { redirect: route.fullPath } }" style="color: var(--primary)">{{ pick('登录', 'Sign in') }}</NuxtLink>
            {{ pick('后可以记录学习笔记、保存学习进度并收藏课程。', 'to take notes, save your progress and bookmark courses.') }}
          </div>
        </div>

        <CommentSection :chapter-id="chapter.id" :comments="data.comments" @refresh="refresh()" />

        <section v-if="data.recommended_courses?.length" class="learn-related">
          <div class="section-head">
            <div>
              <h2 class="section-title" style="font-size: 18px">{{ t('learn.related') }}</h2>
              <p class="section-desc">{{ pick('同分类的其他课程，继续拓展学习', 'More courses in the same category') }}</p>
            </div>
          </div>
          <div class="course-grid learn-related-grid">
            <CourseCard v-for="rc in data.recommended_courses" :key="rc.id" :course="rc" />
          </div>
        </section>
      </div>

      <aside class="learn-toc">
        <div v-if="rendered.toc.length" class="side-card">
          <div class="toc-title">{{ pick('本页目录', 'On this page') }}</div>
          <div class="toc-list">
            <a
              v-for="item in rendered.toc"
              :key="item.id"
              :href="`#${item.id}`"
              class="toc-link"
              :class="`level-${item.level}`"
            >
              {{ item.text }}
            </a>
          </div>
        </div>
      </aside>
    </div>
  </div>
</template>
