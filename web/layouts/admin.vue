<script setup lang="ts">
const route = useRoute()
const router = useRouter()
const { user, logout, isAdmin } = useAuth()

useHead({
  meta: [{ name: 'robots', content: 'noindex, nofollow' }]
})

const adminMenus = [
  { to: '/admin', label: '数据概览', icon: '📊', exact: true },
  { to: '/admin/analytics', label: '运营报表', icon: '📈' },
  { to: '/admin/runs', label: '代码运行', icon: '▶️' },
  { to: '/admin/review', label: '内容审核', icon: '✅' },
  { to: '/admin/categories', label: '分类管理', icon: '🗂️' },
  { to: '/admin/courses', label: '课程管理', icon: '📚' },
  { to: '/admin/paths', label: '学习路径', icon: '🧭' },
  { to: '/admin/comments', label: '评论管理', icon: '💬' },
  { to: '/admin/users', label: '用户管理', icon: '👥' },
  { to: '/admin/site', label: '站点设置', icon: '🎨' },
  { to: '/admin/webhooks', label: 'Webhooks', icon: '🔗' }
]

const staffMenus = [{ to: '/admin/courses', label: '我的课程', icon: '📚' }]

const menus = computed(() => (isAdmin.value ? adminMenus : staffMenus))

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
        <span>BaldSquad 后台</span>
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
        <span>返回前台</span>
      </NuxtLink>
    </aside>

    <div class="admin-main">
      <div class="admin-topbar">
        <div class="admin-topbar-title">内容管理后台</div>
        <div class="flex items-center gap-2" style="display: flex; align-items: center; gap: 10px">
          <span class="muted small">{{ user?.username }}（管理员）</span>
          <button class="btn btn-outline btn-sm" @click="handleLogout">退出登录</button>
        </div>
      </div>
      <div class="admin-content">
        <slot />
      </div>
    </div>
  </div>
</template>
