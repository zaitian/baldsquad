<script setup lang="ts">
const route = useRoute()
const router = useRouter()
const { user, token, fetchMe, logout, isAdmin } = useAuth()
const keyword = ref('')

if (token.value && !user.value) {
  await fetchMe()
}

function submitSearch() {
  const q = keyword.value.trim()
  if (!q) return
  router.push({ path: '/search', query: { q } })
}

async function handleLogout() {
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
          <span>BaldSquad</span>
        </NuxtLink>

        <nav class="nav">
          <NuxtLink to="/" class="nav-link" :class="{ active: route.path === '/' }">首页</NuxtLink>
          <NuxtLink to="/courses" class="nav-link" :class="{ active: isActive('/courses') || isActive('/category') }">全部课程</NuxtLink>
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
              <span class="small">{{ user.username }}</span>
            </NuxtLink>
            <button class="btn btn-ghost btn-sm" @click="handleLogout">退出</button>
          </template>
          <template v-else>
            <NuxtLink to="/login" class="btn btn-ghost btn-sm">登录</NuxtLink>
            <NuxtLink to="/register" class="btn btn-primary btn-sm">免费注册</NuxtLink>
          </template>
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
