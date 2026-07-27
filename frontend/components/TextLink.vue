<script setup lang="ts">
import { ArrowUpRight, ArrowRight } from '@lucide/vue'
defineProps<{to?:string;href?:string;external?:boolean}>()
</script>
<template>
  <NuxtLink v-if="to" :to="to" class="inline-flex items-center gap-2 font-semibold text-brand-blue underline decoration-transparent transition hover:decoration-current"><slot/><ArrowRight :size="17" aria-hidden="true"/></NuxtLink>
  <a v-else :href="href" :target="external?'_blank':undefined" :rel="external?'noopener noreferrer':undefined" class="inline-flex items-center gap-2 font-semibold text-brand-blue underline decoration-transparent transition hover:decoration-current"><slot/><ArrowUpRight v-if="external" :size="17" aria-hidden="true"/><ArrowRight v-else :size="17" aria-hidden="true"/></a>
</template>
