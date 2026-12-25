<script setup lang="ts">
const route = useRoute()
const router = useRouter()
const { user, logout, isAdmin } = useAuth()
const { pick } = useLocale()

useHead({
  meta: [{ name: 'robots', content: 'noindex, nofollow' }]
})

const adminMenus = computed(() => [
  { to: '/admin', label: pick('数据概览', 'Overview'), icon: '📊', exact: true },
  { to: '/admin/analytics', label: pick('运营报表', 'Analytics'), icon: '📈' },
  { to: '/admin/runs', label: pick('代码运行', 'Code Runs'), icon: '▶️' },
  { to: '/admin/review', label: pick('内容审核', 'Review'), icon: '✅' },
  { to: '/admin/categories', label: pick('分类管理', 'Categories'), icon: '🗂️' },
  { to: '/admin/courses', label: pick('课程管理', 'Courses'), icon: '📚' },
  { to: '/admin/paths', label: pick('学习路径', 'Learning Paths'), icon: '🧭' },
  { to: '/admin/comments', label: pick('评论管理', 'Comments'), icon: '💬' },
  { to: '/admin/users', label: pick('用户管理', 'Users'), icon: '👥' },
  { to: '/admin/site', label: pick('站点设置', 'Site Settings'), icon: '🎨' },
  { to: '/admin/webhooks', label: 'Webhooks', icon: '🔗' }
])

const staffMenus = computed(() => [{ to: '/admin/courses', label: pick('我的课程', 'My Courses'), icon: '📚' }])

const menus = computed(() => (isAdmin.value ? adminMenus.value : staffMenus.value))

function isActive(menu: { to: string; exact?: boolean }) {
  if (menu.exact) return route.path === menu.to
  return route.path === menu.to || route.path.startsWith(menu.to + '/')
}

async function handleLogout() {
  await logout()
  router.push('/login')
}
</script>

<template>
  <div class="admin-shell">
    <aside class="admin-sidebar">
      <NuxtLink to="/admin" class="admin-brand">
        <span class="brand-logo">B</span>
        <span>{{ pick('BaldSquad 后台', 'BaldSquad Admin') }}</span>
      </NuxtLink>
      <NuxtLink
        v-for="menu in menus"
        :key="menu.to"
        :to="menu.to"
        class="admin-nav-link"
        :class="{ active: isActive(menu) }"
      >
        <span>{{ menu.icon }}</span>
        <span>{{ menu.label }}</span>
      </NuxtLink>
      <div style="flex: 1"></div>
      <NuxtLink to="/" class="admin-nav-link">
        <span>🏠</span>
        <span>{{ pick('返回前台', 'Back to site') }}</span>
      </NuxtLink>
    </aside>

    <div class="admin-main">
      <div class="admin-topbar">
        <div class="admin-topbar-title">{{ pick('内容管理后台', 'Content Management') }}</div>
        <div class="flex items-center gap-2" style="display: flex; align-items: center; gap: 10px">
          <span class="muted small">{{ user?.username }}{{ pick('（管理员）', ' (Admin)') }}</span>
          <button class="btn btn-outline btn-sm" @click="handleLogout">{{ pick('退出登录', 'Sign out') }}</button>
        </div>
      </div>
      <div class="admin-content">
        <slot />
      </div>
    </div>
  </div>
</template>
