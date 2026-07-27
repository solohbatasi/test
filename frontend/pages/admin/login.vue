<script setup lang="ts">
import type { AdminUser } from '~/composables/useAdminAuth'
definePageMeta({layout:false})
useHead({title:'Sign in'})
const route=useRoute();const email=ref('');const password=ref('');const pending=ref(false);const error=ref('')
const submit=async()=>{
 pending.value=true;error.value=''
 try{const result=await $fetch<{data:{user:AdminUser;csrf_token:string}}>('/api/v1/auth/login',{method:'POST',credentials:'include',body:{email:email.value,password:password.value}});useAdminAuth().user.value=result.data.user;await navigateTo(typeof route.query.redirect==='string'?route.query.redirect:'/admin')}
 catch{error.value='The email or password is incorrect.'}
 finally{pending.value=false}
}
</script>
<template><main class="grid min-h-screen place-items-center p-6"><section class="w-full max-w-sm">
  <p class="text-sm font-semibold text-blue-800">Kadi Labs Administration</p><h1 class="mt-3 text-3xl font-semibold">Sign in</h1>
  <p v-if="route.query.expired" class="mt-4 border-l-4 border-amber-500 bg-amber-50 p-3 text-sm">Your session has expired. Sign in again.</p>
  <form class="mt-8 space-y-5" @submit.prevent="submit">
    <div><label for="email" class="block text-sm font-medium">Email address</label><input id="email" v-model.trim="email" autocomplete="username" type="email" required class="mt-2 w-full border border-slate-300 bg-white px-3 py-2"/></div>
    <div><label for="password" class="block text-sm font-medium">Password</label><input id="password" v-model="password" autocomplete="current-password" type="password" required class="mt-2 w-full border border-slate-300 bg-white px-3 py-2"/></div>
    <p v-if="error" role="alert" class="text-sm text-red-700">{{error}}</p>
    <button :disabled="pending" class="w-full bg-slate-950 px-4 py-3 font-medium text-white disabled:opacity-60">{{pending?'Signing in…':'Sign in'}}</button>
  </form>
</section></main></template>
