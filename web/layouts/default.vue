<script setup lang="ts">
const route = useRoute()
const router = useRouter()
const { user, token, fetchMe, logout, isAdmin } = useAuth()
const { unreadCount, refreshUnread, setUnread } = useNotifications()
const keyword = ref('')
const menuOpen = ref(false)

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
          <span class="brand-logo">B</span>
          <span class="brand-text">BaldSquad</span>
        </NuxtLink>

        <nav class="nav">
          <NuxtLink to="/" class="nav-link" :class="{ active: route.path === '/' }">首页</NuxtLink>
          <NuxtLink to="/courses" class="nav-link" :class="{ active: isActive('/courses') || isActive('/category') }">全部课程</NuxtLink>
          <NuxtLink to="/paths" class="nav-link" :class="{ active: isActive('/paths') || isActive('/path') }">学习路径</NuxtLink>
          <NuxtLink v-if="user" to="/me" class="nav-link" :class="{ active: isActive('/me') }">学习中心</NuxtLink>
          <NuxtLink v-if="isAdmin" to="/admin" class="nav-link" :class="{ active: isActive('/admin') }">管理后台</NuxtLink>
        </nav>

        <form class="header-search" @submit.prevent="submitSearch">
          <input v-model="keyword" type="search" placeholder="搜索教程、课程…" aria-label="搜索教程" />
          <span class="search-icon">🔍</span>
        </form>

        <div class="header-actions">
          <template v-if="user">
            <NuxtLink to="/messages" class="icon-link" :class="{ active: isActive('/messages') }" title="我的消息">
              <span class="bell-icon">🔔</span>
              <span v-if="unreadCount > 0" class="nav-badge">{{ unreadCount > 99 ? '99+' : unreadCount }}</span>
            </NuxtLink>
            <NuxtLink to="/me" class="user-chip" title="进入学习中心">
              <UserAvatar :user="user" size="sm" />
              <span class="small user-chip-name">{{ user.username }}</span>
            </NuxtLink>
            <button class="btn btn-ghost btn-sm desktop-only" @click="handleLogout">退出</button>
          </template>
          <template v-else>
            <NuxtLink to="/login" class="btn btn-ghost btn-sm desktop-only">登录</NuxtLink>
            <NuxtLink to="/register" class="btn btn-primary btn-sm desktop-only">免费注册</NuxtLink>
          </template>
          <button
            type="button"
            class="btn btn-outline btn-sm mobile-menu-btn"
            :aria-expanded="menuOpen"
            aria-label="打开导航菜单"
            @click="menuOpen = !menuOpen"
          >
            {{ menuOpen ? '✕' : '☰' }}
          </button>
        </div>
      </div>

      <div v-if="menuOpen" class="mobile-nav-panel">
        <div class="container">
          <form class="mobile-search" @submit.prevent="submitSearch">
            <input v-model="keyword" type="search" placeholder="搜索教程、课程…" aria-label="搜索教程" />
            <button type="submit" class="btn btn-primary btn-sm">搜索</button>
          </form>
          <nav class="mobile-nav-links">
            <NuxtLink to="/" class="mobile-nav-link" :class="{ active: route.path === '/' }">首页</NuxtLink>
            <NuxtLink to="/courses" class="mobile-nav-link" :class="{ active: isActive('/courses') || isActive('/category') }">全部课程</NuxtLink>
            <NuxtLink to="/paths" class="mobile-nav-link" :class="{ active: isActive('/paths') || isActive('/path') }">学习路径</NuxtLink>
            <NuxtLink v-if="user" to="/me" class="mobile-nav-link" :class="{ active: isActive('/me') }">学习中心</NuxtLink>
            <NuxtLink v-if="user" to="/messages" class="mobile-nav-link" :class="{ active: isActive('/messages') }">
              我的消息{{ unreadCount > 0 ? `（${unreadCount}）` : '' }}
            </NuxtLink>
            <NuxtLink v-if="isAdmin" to="/admin" class="mobile-nav-link" :class="{ active: isActive('/admin') }">管理后台</NuxtLink>
          </nav>
          <div class="mobile-nav-actions">
            <template v-if="user">
              <span class="mobile-user">
                <UserAvatar :user="user" size="sm" />
                <span class="muted small">{{ user.username }}</span>
              </span>
              <button class="btn btn-outline btn-sm" @click="handleLogout">退出登录</button>
            </template>
            <template v-else>
              <NuxtLink to="/login" class="btn btn-outline btn-sm">登录</NuxtLink>
              <NuxtLink to="/register" class="btn btn-primary btn-sm">免费注册</NuxtLink>
            </template>
          </div>
        </div>
      </div>
    </header>

    <main>
      <slot />
    </main>

    <footer class="site-footer">
      <div class="container">
        <p><strong>BaldSquad</strong> · 面向编程初学者的在线教程学习平台</p>
        <p>图文教程 · 在线运行代码 · 测验练习 · 学习进度记录</p>
      </div>
    </footer>
  </div>
</template>
