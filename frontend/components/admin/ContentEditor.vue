<script setup lang="ts">
import type { ContentDomain, ContentRecord } from '~/types/content'
const props=defineProps<{domain:ContentDomain;initial?:ContentRecord}>()
const emit=defineEmits<{saved:[ContentRecord]}>()
const api=useContentApi(),saving=ref(false),error=ref(''),dirty=ref(false)
const form=reactive<Partial<ContentRecord>>({...props.initial,status:props.initial?.status||'draft',name:props.initial?.name||'',title:props.initial?.title||'',slug:props.initial?.slug||'',summary:props.initial?.summary||'',body:props.initial?.body||'',is_featured:props.initial?.is_featured||false})
const seo=reactive({meta_title:props.initial?.seo?.meta_title||'',meta_description:props.initial?.seo?.meta_description||'',canonical_url:props.initial?.seo?.canonical_url||'',og_title:props.initial?.seo?.og_title||'',og_description:props.initial?.seo?.og_description||'',noindex:props.initial?.seo?.noindex||false,nofollow:props.initial?.seo?.nofollow||false})
const updateNarrative=(field:string,event:Event)=>{(form as Record<string,unknown>)[field]=(event.target as HTMLTextAreaElement).value}
watch([form,seo],()=>dirty.value=true,{deep:true})
if(import.meta.client)onBeforeRouteLeave(()=>dirty.value&&!confirm('You have unsaved changes. Leave this page?')?false:undefined)
const save=async()=>{saving.value=true;error.value='';try{const r=props.initial?await api.update(props.domain,props.initial.id,form):await api.create(props.domain,form);await api.seo(props.domain,r.data.id,seo);dirty.value=false;emit('saved',r.data);if(!props.initial)await navigateTo(`/admin/${props.domain}/${r.data.id}`)}catch{error.value='Review the validation messages and try again.'}finally{saving.value=false}}
</script>
<template>
  <form class="grid gap-8" @submit.prevent="save">
    <ErrorState v-if="error" title="Unable to save" :description="error"/>
    <section class="grid gap-6 border border-line bg-white p-6 lg:grid-cols-2">
      <label class="grid gap-2 text-sm font-semibold">{{domain==='case-studies'?'Title':'Name'}}<input v-if="domain==='case-studies'" v-model.trim="form.title" required class="min-h-11 border border-line px-3"><input v-else v-model.trim="form.name" required class="min-h-11 border border-line px-3"></label>
      <label class="grid gap-2 text-sm font-semibold">Slug<input v-model.trim="form.slug" required pattern="[a-z0-9-]+" class="min-h-11 border border-line px-3"></label>
      <label class="grid gap-2 text-sm font-semibold lg:col-span-2">Summary<textarea v-model.trim="form.summary" required minlength="10" rows="3" class="border border-line p-3"/></label>
      <label class="grid gap-2 text-sm font-semibold lg:col-span-2">Body<textarea v-model="form.body" rows="10" class="border border-line p-3"/></label>
      <template v-if="domain==='products'"><label class="grid gap-2 text-sm font-semibold">External URL<input v-model.trim="form.external_url" type="url" class="min-h-11 border border-line px-3"></label><label class="grid gap-2 text-sm font-semibold">Link label<input v-model.trim="form.external_url_label" class="min-h-11 border border-line px-3"></label><label class="grid gap-2 text-sm font-semibold lg:col-span-2">Problem statement<textarea v-model="form.problem_statement" rows="4" class="border border-line p-3"/></label><label class="grid gap-2 text-sm font-semibold lg:col-span-2">Solution overview<textarea v-model="form.solution_overview" rows="4" class="border border-line p-3"/></label></template>
      <template v-if="domain==='services'"><label class="grid gap-2 text-sm font-semibold lg:col-span-2">Problems addressed<textarea v-model="form.problems_addressed" rows="4" class="border border-line p-3"/></label><label class="grid gap-2 text-sm font-semibold lg:col-span-2">Delivery approach<textarea v-model="form.delivery_approach" rows="4" class="border border-line p-3"/></label></template>
      <template v-if="domain==='case-studies'"><label v-for="field in ['ownership_statement','challenge','approach','solution','architecture_summary','outcomes']" :key="field" class="grid gap-2 text-sm font-semibold lg:col-span-2">{{field.replaceAll('_',' ')}}<textarea :value="String(form[field as keyof typeof form]||'')" rows="4" class="border border-line p-3" @input="updateNarrative(field,$event)"/></label></template>
    </section>
    <section class="grid gap-6 border border-line bg-white p-6 lg:grid-cols-2"><label class="grid gap-2 text-sm font-semibold">Status<select v-model="form.status" class="min-h-11 border border-line px-3"><option value="draft">Draft</option><option value="scheduled">Scheduled</option><option value="published">Published</option><option value="archived">Archived</option></select></label><label class="grid gap-2 text-sm font-semibold">Publication time<input v-model="form.published_at" type="datetime-local" class="min-h-11 border border-line px-3"></label><label class="flex items-center gap-3 text-sm font-semibold"><input v-model="form.is_featured" type="checkbox">Featured</label></section>
    <MediaSelector v-model="form.cover_media_id"/>
    <SeoEditor v-model="seo"/>
    <div class="flex gap-3"><AppButton>{{saving?'Saving…':'Save'}}</AppButton><AppButton v-if="initial" :to="`/${domain}/${initial.slug}`" variant="secondary">Preview public URL</AppButton></div>
  </form>
</template>
