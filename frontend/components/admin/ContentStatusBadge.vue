<script setup lang="ts">import type{ContentStatus}from'~/types/content';defineProps<{status:ContentStatus}>()</script>
<template><span class="inline-flex px-2.5 py-1 text-xs font-semibold capitalize" :class="{draft:'bg-slate-100 text-slate-700',scheduled:'bg-amber-50 text-warning',published:'bg-green-50 text-success',archived:'bg-red-50 text-danger'}[status]">{{status}}</span></template>
