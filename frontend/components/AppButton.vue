<script setup lang="ts">
withDefaults(defineProps<{to?:string;href?:string;variant?:'primary'|'secondary'|'light';label?:string}>(),{variant:'primary'})
const styles={primary:'bg-brand-blue text-white hover:bg-deep-navy',secondary:'border border-line bg-white text-ink hover:border-brand-blue hover:text-brand-blue',light:'bg-white text-deep-navy hover:bg-soft'}
</script>
<template>
  <NuxtLink v-if="to" :to="to" class="type-button inline-flex min-h-11 items-center justify-center gap-2 px-5 py-3 transition-colors" :class="styles[variant]" :aria-label="label"><slot /></NuxtLink>
  <a v-else-if="href" :href="href" target="_blank" rel="noopener noreferrer" class="type-button inline-flex min-h-11 items-center justify-center gap-2 px-5 py-3 transition-colors" :class="styles[variant]" :aria-label="label"><slot /></a>
  <button v-else type="button" class="type-button inline-flex min-h-11 items-center justify-center gap-2 px-5 py-3 transition-colors" :class="styles[variant]"><slot /></button>
</template>
