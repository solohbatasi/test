<script setup lang="ts">
defineProps<{ inverse?: boolean }>()
const failed = ref(false)
</script>
<template>
  <span class="relative inline-flex h-14 w-[11.875rem] items-center overflow-hidden" aria-label="Kadi Labs">
    <img v-if="!failed" src="/brand/kadi-labs-logo.png" width="1254" height="1254" alt="Kadi Labs — Innovate. Build. Transform." class="absolute left-[-0.75rem] top-[-4.4rem] size-[13.35rem] max-w-none" @error="failed=true">
    <span v-else class="text-xl font-semibold tracking-[-0.04em]" :class="inverse?'text-white':'text-deep-navy'">Kadi Labs</span>
  </span>
</template>
