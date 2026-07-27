export default defineNuxtRouteMiddleware(async (to) => {
  if (!to.path.startsWith('/admin') || to.path === '/admin/login') return
  const auth = useAdminAuth()
  if (auth.user.value) return
  try { await auth.fetchMe() }
  catch { return navigateTo({ path: '/admin/login', query: { redirect: to.fullPath, expired: '1' } }) }
})
