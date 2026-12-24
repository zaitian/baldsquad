export default defineNuxtRouteMiddleware(async (to) => {
  const { token, fetchMe, user } = useAuth()
  if (!token.value) {
    return navigateTo({ path: '/login', query: { redirect: to.fullPath } })
  }
  await fetchMe()
  if (!user.value) {
    return navigateTo({ path: '/login', query: { redirect: to.fullPath } })
  }
  if (user.value.role !== 'admin') {
    return navigateTo('/')
  }
})
