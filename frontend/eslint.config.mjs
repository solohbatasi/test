import js from '@eslint/js'
import globals from 'globals'
import tseslint from 'typescript-eslint'
import pluginVue from 'eslint-plugin-vue'
import vueParser from 'vue-eslint-parser'

export default [
  { ignores: ['.nuxt/**', '.output/**', 'node_modules/**'] },
  js.configs.recommended,
  ...tseslint.configs.recommended,
  ...pluginVue.configs['flat/recommended'],
  {
    files: ['**/*.{ts,vue}'],
    languageOptions: {
      parser: vueParser,
      parserOptions: { parser: tseslint.parser, extraFileExtensions: ['.vue'], sourceType: 'module' },
      globals: {
        ...globals.browser, ...globals.node,
        defineNuxtConfig: 'readonly', definePageMeta: 'readonly', defineNuxtRouteMiddleware: 'readonly',
        useHead: 'readonly', useSeoMeta: 'readonly', useFetch: 'readonly', useState: 'readonly',
        useCookie: 'readonly', useRoute: 'readonly', navigateTo: 'readonly', abortNavigation: 'readonly',
        useAdminAuth: 'readonly', usePublicSite: 'readonly', useContentApi: 'readonly', useAsyncData: 'readonly', $fetch: 'readonly',
        createError: 'readonly', clearError: 'readonly', defineEventHandler: 'readonly', useRuntimeConfig: 'readonly',
        getRouterParam: 'readonly', proxyRequest: 'readonly', ref: 'readonly', computed: 'readonly',
        watch: 'readonly', nextTick: 'readonly', onMounted: 'readonly', onBeforeUnmount: 'readonly', onBeforeRouteLeave: 'readonly', reactive: 'readonly',
        defineProps: 'readonly', withDefaults: 'readonly'
      }
    },
    rules: {
      'vue/multi-word-component-names': 'off',
      'vue/max-attributes-per-line': 'off',
      'vue/singleline-html-element-content-newline': 'off',
      'vue/multiline-html-element-content-newline': 'off',
      'vue/html-self-closing': 'off',
      'vue/html-closing-bracket-spacing': 'off',
      'vue/mustache-interpolation-spacing': 'off',
      'vue/require-default-prop': 'off'
    }
  }
]
