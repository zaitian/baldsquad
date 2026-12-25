<script setup lang="ts">
const route = useRoute()
const router = useRouter()
const { user, token, fetchMe, logout, isStaff } = useAuth()
const { unreadCount, refreshUnread, setUnread } = useNotifications()
const { siteConfig, loadSiteConfig } = useSiteConfig()
const { t, toggleLocale, pick } = useLocale()
const keyword = ref('')
const menuOpen = ref(false)

await loadSiteConfig()

if (token.value && !user.value) {
  await fetchMe()
}

if (user.value) {
  await refreshUnread()
}

watch(() => route.fullPath, () => {
  menuOpen.value = false
  if (user.value) {
    refreshUnread()
  }
})

function submitSearch() {
  const q = keyword.value.trim()
  if (!q) return
  menuOpen.value = false
  router.push({ path: '/search', query: { q } })
}

async function handleLogout() {
  menuOpen.value = false
  await logout()
  setUnread(0)
  router.push('/')
}

const isActive = (path: string) => route.path === path || route.path.startsWith(path + '/')
</script>

<template>
  <div class="site-shell">
    <header class="site-header">
      <div class="container header-inner">
        <NuxtLink to="/" class="brand">
          <span class="brand-logo">{{ (siteConfig.site_name || 'B').slice(0, 1).toUpperCase() }}</span>
          <span class="brand-text">{{ siteConfig.site_name || 'BaldSquad' }}</span>
        </NuxtLink>

        <nav class="nav">
          <NuxtLink to="/" class="nav-link" :class="{ active: route.path === '/' }">{{ t('nav.home') }}</NuxtLink>
          <NuxtLink to="/courses" class="nav-link" :class="{ active: isActive('/courses') || isActive('/category') }">{{ t('nav.courses') }}</NuxtLink>
          <NuxtLink to="/paths" class="nav-link" :class="{ active: isActive('/paths') || isActive('/path') }">{{ t('nav.paths') }}</NuxtLink>
          <NuxtLink v-if="user" to="/me" class="nav-link" :class="{ active: isActive('/me') }">{{ t('nav.me') }}</NuxtLink>
          <NuxtLink v-if="isStaff" to="/admin" class="nav-link" :class="{ active: isActive('/admin') }">{{ t('nav.admin') }}</NuxtLink>
        </nav>

        <form class="header-search" @submit.prevent="submitSearch">
          <input v-model="keyword" type="search" :placeholder="t('search.headerPlaceholder')" aria-label="搜索教程" />
          <span class="search-icon">🔍</span>
        </form>

        <div class="header-actions">
          <button type="button" class="lang-switch" :title="t('lang.switch')" @click="toggleLocale">{{ t('lang.button') }}</button>
          <template v-if="user">
            <NuxtLink to="/messages" class="icon-link" :class="{ active: isActive('/messages') }" :title="t('nav.messages')">
              <span class="bell-icon">🔔</span>
              <span v-if="unreadCount > 0" class="nav-badge">{{ unreadCount > 99 ? '99+' : unreadCount }}</span>
            </NuxtLink>
            <NuxtLink to="/me" class="user-chip" :title="t('nav.me')">
              <UserAvatar :user="user" size="sm" />
              <span class="small user-chip-name">{{ user.username }}</span>
            </NuxtLink>
            <button class="btn btn-ghost btn-sm desktop-only" @click="handleLogout">{{ t('action.logout') }}</button>
          </template>
          <template v-else>
            <NuxtLink to="/login" class="btn btn-ghost btn-sm desktop-only">{{ t('action.login') }}</NuxtLink>
            <NuxtLink to="/register" class="btn btn-primary btn-sm desktop-only">{{ t('action.register') }}</NuxtLink>
          </template>
          <button
            type="button"
            class="btn btn-outline btn-sm mobile-menu-btn"
            :aria-expanded="menuOpen"
            :aria-label="pick('打开导航菜单', 'Open navigation menu')"
            @click="menuOpen = !menuOpen"
          >
            {{ menuOpen ? '✕' : '☰' }}
          </button>
        </div>
      </div>

      <div v-if="menuOpen" class="mobile-nav-panel">
        <div class="container">
          <form class="mobile-search" @submit.prevent="submitSearch">
            <input v-model="keyword" type="search" :placeholder="t('search.headerPlaceholder')" :aria-label="pick('搜索教程', 'Search tutorials')" />
            <button type="submit" class="btn btn-primary btn-sm">{{ t('action.search') }}</button>
          </form>
          <nav class="mobile-nav-links">
            <NuxtLink to="/" class="mobile-nav-link" :class="{ active: route.path === '/' }">{{ t('nav.home') }}</NuxtLink>
            <NuxtLink to="/courses" class="mobile-nav-link" :class="{ active: isActive('/courses') || isActive('/category') }">{{ t('nav.courses') }}</NuxtLink>
            <NuxtLink to="/paths" class="mobile-nav-link" :class="{ active: isActive('/paths') || isActive('/path') }">{{ t('nav.paths') }}</NuxtLink>
            <NuxtLink v-if="user" to="/me" class="mobile-nav-link" :class="{ active: isActive('/me') }">{{ t('nav.me') }}</NuxtLink>
            <NuxtLink v-if="user" to="/messages" class="mobile-nav-link" :class="{ active: isActive('/messages') }">
              {{ t('nav.messages') }}{{ unreadCount > 0 ? `（${unreadCount}）` : '' }}
            </NuxtLink>
            <NuxtLink v-if="isStaff" to="/admin" class="mobile-nav-link" :class="{ active: isActive('/admin') }">{{ t('nav.admin') }}</NuxtLink>
          </nav>
          <div class="mobile-nav-actions">
            <template v-if="user">
              <span class="mobile-user">
                <UserAvatar :user="user" size="sm" />
                <span class="muted small">{{ user.username }}</span>
              </span>
              <button class="btn btn-outline btn-sm" @click="handleLogout">{{ t('action.logoutMobile') }}</button>
            </template>
            <template v-else>
              <NuxtLink to="/login" class="btn btn-outline btn-sm">{{ t('action.login') }}</NuxtLink>
              <NuxtLink to="/register" class="btn btn-primary btn-sm">{{ t('action.register') }}</NuxtLink>
            </template>
            <button type="button" class="btn btn-ghost btn-sm" @click="toggleLocale">{{ t('lang.button') }}</button>
          </div>
        </div>
      </div>
    </header>

    <div v-if="siteConfig.announcement" class="site-announcement">
      <div class="container">📢 {{ siteConfig.announcement }}</div>
    </div>

    <main>
      <slot />
    </main>

    <footer class="site-footer">
      <div class="container">
        <p><strong>{{ siteConfig.site_name || 'BaldSquad' }}</strong> · {{ t('footer.tagline') }}</p>
        <p>{{ siteConfig.footer_text }}</p>
        <p class="small"><NuxtLink to="/developers">{{ pick('开发者文档（开放 API / Webhooks）', 'Developer docs (Open API / Webhooks)') }}</NuxtLink></p>
      </div>
    </footer>
  </div>
</template>
