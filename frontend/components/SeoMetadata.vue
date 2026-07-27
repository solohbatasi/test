<script setup lang="ts">
const props=defineProps<{title:string;description:string;canonical?:string}>()
useSeoMeta({title:props.title,description:props.description,ogTitle:props.title,ogDescription:props.description,ogType:'website',twitterCard:'summary_large_image'})
useHead(()=>({link:props.canonical?[{rel:'canonical',href:props.canonical}]:[],script:[{type:'application/ld+json',children:JSON.stringify({'@context':'https://schema.org','@type':'Organization',name:'Kadi Labs',slogan:'Innovate. Build. Transform.'})}]}))
</script>
<template><span v-if="false" aria-hidden="true"></span></template>
