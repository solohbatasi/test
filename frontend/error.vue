<script setup lang="ts">
const props=defineProps<{error:{statusCode?:number;statusMessage?:string}}>()
const reset=()=>clearError({redirect:'/'})
useSeoMeta({title:()=>props.error.statusCode===404?'Page not found | Kadi Labs':'Something went wrong | Kadi Labs',robots:'noindex,nofollow'})
</script>
<template><NuxtLayout><main id="main-content"><AppContainer><section class="section-space max-w-2xl"><p class="type-eyebrow text-brand-blue">Error {{error.statusCode||500}}</p><h1 class="type-h1 mt-5">{{error.statusCode===404?'This page could not be found.':'Something went wrong.'}}</h1><p class="type-body-lg mt-6 text-muted">{{error.statusCode===404?'The address may have changed or the page may no longer exist.':'The request could not be completed. Please try again.'}}</p><button class="mt-8 bg-brand-blue px-5 py-3 font-semibold text-white" @click="reset">Return home</button></section></AppContainer></main></NuxtLayout></template>
