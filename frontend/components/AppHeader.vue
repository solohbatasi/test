<script setup lang="ts">
const items=[{label:'Products',to:'/products'},{label:'Services',to:'/services'},{label:'Industries',to:'/industries'},{label:'Case Studies',to:'/case-studies'},{label:'About',to:'/about'},{label:'Insights',to:'/insights'},{label:'Contact',to:'/contact'}]
const scrolled=ref(false);const update=()=>{scrolled.value=window.scrollY>12}
onMounted(()=>{update();window.addEventListener('scroll',update,{passive:true})});onBeforeUnmount(()=>window.removeEventListener('scroll',update))
</script>
<template><header class="sticky top-0 z-40 border-b transition-colors" :class="scrolled?'border-line bg-white/95 backdrop-blur-sm':'border-transparent bg-white'"><AppContainer><div class="flex h-20 items-center justify-between gap-8"><NuxtLink to="/" aria-label="Kadi Labs home"><BrandLogo/></NuxtLink><DesktopNavigation :items="items"/><div class="hidden xl:block"><AppButton to="/contact">Start a Project</AppButton></div><MobileNavigation :items="items"/></div></AppContainer></header></template>
