const STAFF_ONLY_PREFIXES = ['/admin/courses', '/admin/chapters']

export default defineNuxtRouteMiddleware(async (to) => {
  const { token, fetchMe, user } = useAuth()
  if (!token.value) {
    return navigateTo({ path: '/login', query: { redirect: to.fullPath } })
  }
  await fetchMe()
  if (!user.value) {
    return navigateTo({ path: '/login', query: { redirect: to.fullPath } })
  }
  const role = user.value.role
  if (role === 'admin') return
  if (role !== 'teacher' && role !== 'assistant') {
    return navigateTo('/')
  }
  // 教师 / 助教只能进入课程与章节内容管理页面，其余后台页面跳回我的课程
  const allowed = STAFF_ONLY_PREFIXES.some((prefix) => to.path === prefix || to.path.startsWith(prefix + '/'))
  if (!allowed) {
    return navigateTo('/admin/courses')
  }
})
