<script setup lang="ts">defineProps<{title:string;description:string}>()</script>
<template><div class="border border-dashed border-line bg-soft p-8 text-center"><h3 class="type-h3">{{title}}</h3><p class="type-body mx-auto mt-3 max-w-xl text-muted">{{description}}</p><div class="mt-6"><slot/></div></div></template>
