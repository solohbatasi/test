<script setup lang="ts">
type Seo={meta_title:string;meta_description:string;canonical_url:string;og_title:string;og_description:string;noindex:boolean;nofollow:boolean}
const model=defineModel<Seo>({required:true})
</script>
<template>
  <fieldset class="grid gap-5 border border-line bg-white p-6 lg:grid-cols-2">
    <legend class="px-2 text-lg font-semibold">Search and sharing</legend>
    <label class="grid gap-2 text-sm font-semibold">Meta title<input v-model.trim="model.meta_title" maxlength="70" class="min-h-11 border border-line px-3"></label>
    <label class="grid gap-2 text-sm font-semibold">Canonical URL<input v-model.trim="model.canonical_url" type="url" class="min-h-11 border border-line px-3"></label>
    <label class="grid gap-2 text-sm font-semibold lg:col-span-2">Meta description<textarea v-model.trim="model.meta_description" maxlength="170" rows="3" class="border border-line p-3"></textarea></label>
    <label class="grid gap-2 text-sm font-semibold">Social title<input v-model.trim="model.og_title" class="min-h-11 border border-line px-3"></label>
    <label class="grid gap-2 text-sm font-semibold">Social description<input v-model.trim="model.og_description" class="min-h-11 border border-line px-3"></label>
    <label class="flex items-center gap-2 text-sm"><input v-model="model.noindex" type="checkbox">Do not index</label>
    <label class="flex items-center gap-2 text-sm"><input v-model="model.nofollow" type="checkbox">Do not follow links</label>
  </fieldset>
</template>
