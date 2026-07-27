export default defineNuxtRouteMiddleware(() => {
  if (!import.meta.dev) return abortNavigation(createError({ statusCode: 404, statusMessage: 'Page not found' }))
})
