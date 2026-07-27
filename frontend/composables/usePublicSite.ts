export interface PublicSiteSettings {
  contact_email?: string
  social_links?: Array<{ label: string; url: string }>
}

export const usePublicSite = () => useFetch<{ data: PublicSiteSettings }>('/api/v1/public/site', {
  key: 'public-site-settings',
  server: true,
  lazy: true,
  timeout: 2500,
  default: () => ({ data: {} })
})
