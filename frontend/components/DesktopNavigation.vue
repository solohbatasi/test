<script setup lang="ts">defineProps<{items:{label:string;to:string}[]}>()</script>
<template><nav class="hidden items-center gap-6 xl:flex" aria-label="Primary navigation"><NuxtLink v-for="item in items" :key="item.to" :to="item.to" class="type-nav py-3 text-ink transition-colors hover:text-brand-blue" active-class="text-brand-blue">{{item.label}}</NuxtLink></nav></template>
