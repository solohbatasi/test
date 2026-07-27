export interface AdminUser {
  id: string
  full_name: string
  email: string
  status: 'active' | 'suspended' | 'disabled'
  roles: string[]
  permissions: string[]
}
export const useAdminAuth = () => {
  const user = useState<AdminUser | null>('admin-user', () => null)
  const csrf = useCookie<string | null>('kadi_csrf', { sameSite: 'strict' })
  const loading = useState('admin-auth-loading', () => false)
  const csrfHeaders = computed<Record<string,string>>(() => csrf.value ? {'X-CSRF-Token':csrf.value}:{} as Record<string,string>)
  const fetchMe = async () => {
    loading.value = true
    try {
      const result = await $fetch<{data:{user:AdminUser}}>('/api/v1/auth/me', { credentials: 'include' })
      user.value = result.data.user
      return user.value
    } finally { loading.value = false }
  }
  const can = (permission: string) => hasPermission(user.value?.permissions, permission)
  const logout = async () => {
    await $fetch('/api/v1/auth/logout', { method: 'POST', credentials: 'include', headers: csrf.value ? {'X-CSRF-Token':csrf.value}:{} })
    user.value = null
    await navigateTo('/admin/login')
  }
  return { user, csrf, csrfHeaders, loading, fetchMe, can, logout }
}
