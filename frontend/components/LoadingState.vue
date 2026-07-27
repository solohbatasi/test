<script setup lang="ts">withDefaults(defineProps<{label?:string;rows?:number}>(),{label:'Loading content',rows:3})</script>
<template><div role="status" :aria-label="label" class="space-y-3"><span class="sr-only">{{label}}</span><div v-for="row in rows" :key="row" class="h-4 animate-pulse bg-slate-200" :class="row===rows?'w-2/3':'w-full'"></div></div></template>
