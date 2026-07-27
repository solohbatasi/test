<script setup lang="ts">
import { LayoutDashboard, UserRound, LogOut, Inbox, BriefcaseBusiness, Settings, Images } from '@lucide/vue'
const auth=useAdminAuth()
const links=computed(()=>[
  {to:'/admin',label:'Overview',icon:LayoutDashboard,show:true},
  {to:'/admin/products',label:'Products',icon:LayoutDashboard,show:auth.can('products.view')},
  {to:'/admin/services',label:'Services',icon:LayoutDashboard,show:auth.can('services.view')},
  {to:'/admin/industries',label:'Industries',icon:LayoutDashboard,show:auth.can('industries.view')},
  {to:'/admin/case-studies',label:'Case Studies',icon:LayoutDashboard,show:auth.can('case_studies.view')},
  {to:'/admin/careers',label:'Careers',icon:BriefcaseBusiness,show:auth.can('careers.view')},
  {to:'/admin/inquiries',label:'Inquiries',icon:Inbox,show:auth.can('inquiries.view')},
  {to:'/admin/applications',label:'Applications',icon:BriefcaseBusiness,show:auth.can('applications.view')},
  {to:'/admin/media',label:'Media',icon:Images,show:auth.can('media.view')},
  {to:'/admin/settings',label:'Site settings',icon:Settings,show:auth.can('settings.view')},
  {to:'/admin/account',label:'Account',icon:UserRound,show:true},
  {to:'/admin/users',label:'Users',icon:UserRound,show:auth.can('users.view')}
].filter(x=>x.show))
</script>
<template>
  <div class="min-h-screen md:grid md:grid-cols-[16rem_1fr]">
    <aside class="border-r border-slate-200 bg-white p-5" aria-label="Administration">
      <NuxtLink to="/admin" class="text-lg font-semibold">Kadi Labs</NuxtLink>
      <p class="mt-1 text-xs uppercase tracking-widest text-slate-500">Administration</p>
      <nav class="mt-8 space-y-1" aria-label="Admin navigation">
        <NuxtLink v-for="link in links" :key="link.to" :to="link.to" class="flex items-center gap-3 px-3 py-2 text-sm hover:bg-slate-100" active-class="bg-slate-100 font-medium"><component :is="link.icon" :size="18"/>{{link.label}}</NuxtLink>
      </nav>
      <button class="mt-8 flex items-center gap-2 text-sm" type="button" @click="auth.logout"><LogOut :size="18"/>Sign out</button>
    </aside>
    <main class="p-6 md:p-10"><slot/></main>
  </div>
</template>
