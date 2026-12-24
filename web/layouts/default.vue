<script setup lang="ts">
const route = useRoute()
const router = useRouter()
const { user, token, fetchMe, logout, isAdmin } = useAuth()
const keyword = ref('')
const menuOpen = ref(false)

if (token.value && !user.value) {
  await fetchMe()
}

watch(() => route.fullPath, () => {
  menuOpen.value = false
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
            <NuxtLink to="/me" class="user-chip" title="进入学习中心">
              <span class="user-avatar">{{ user.username.slice(0, 1).toUpperCase() }}</span>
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
            <NuxtLink v-if="isAdmin" to="/admin" class="mobile-nav-link" :class="{ active: isActive('/admin') }">管理后台</NuxtLink>
          </nav>
          <div class="mobile-nav-actions">
            <template v-if="user">
              <span class="muted small">{{ user.username }}</span>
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
