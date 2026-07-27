import tailwindcss from '@tailwindcss/vite'

export default defineNuxtConfig({
  compatibilityDate: '2025-01-01',
  devtools: { enabled: false },
  css: ['@fontsource-variable/inter/index.css', '~/assets/css/main.css'],
  vite: { plugins: [tailwindcss()] },
  runtimeConfig: { apiOrigin: process.env.API_ORIGIN || 'http://localhost:8080' },
  typescript: { strict: true },
  app: {
    head: {
      htmlAttrs: { lang: 'en' },
      titleTemplate: '%s',
      meta: [{ name: 'theme-color', content: '#ffffff' }]
    }
  }
})
