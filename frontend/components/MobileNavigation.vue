<script setup lang="ts">
import { Menu, X } from '@lucide/vue'
defineProps<{items:{label:string;to:string}[]}>()
const open=ref(false);const closeButton=ref<HTMLButtonElement>();const trigger=ref<HTMLButtonElement>()
const close=()=>{open.value=false;nextTick(()=>trigger.value?.focus())}
const onKey=(e:KeyboardEvent)=>{if(e.key==='Escape'&&open.value)close()}
watch(open,(value)=>{if(value)nextTick(()=>closeButton.value?.focus());if(import.meta.client)document.body.style.overflow=value?'hidden':''})
onMounted(()=>document.addEventListener('keydown',onKey));onBeforeUnmount(()=>{document.removeEventListener('keydown',onKey);document.body.style.overflow=''})
</script>
<template>
  <button ref="trigger" type="button" class="inline-flex size-11 items-center justify-center xl:hidden" :aria-expanded="open" aria-controls="mobile-menu" aria-label="Open navigation" @click="open=true"><Menu aria-hidden="true"/></button>
  <Teleport to="body"><div v-if="open" id="mobile-menu" class="fixed inset-0 z-50 bg-white xl:hidden" role="dialog" aria-modal="true" aria-label="Navigation">
    <div class="flex h-20 items-center justify-between border-b border-line px-5"><BrandLogo/><button ref="closeButton" type="button" class="inline-flex size-11 items-center justify-center" aria-label="Close navigation" @click="close"><X aria-hidden="true"/></button></div>
    <nav class="grid px-5 py-8" aria-label="Mobile navigation"><NuxtLink v-for="item in items" :key="item.to" :to="item.to" class="border-b border-line py-4 text-xl font-medium" @click="close">{{item.label}}</NuxtLink><AppButton to="/contact" class="mt-8" @click="close">Start a Project</AppButton></nav>
  </div></Teleport>
</template>
