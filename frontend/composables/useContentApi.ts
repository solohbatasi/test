import type { APIItem,APIList,ContentDomain,ContentRecord } from '~/types/content'
export const useContentApi=()=>{
 const {csrf}=useAdminAuth()
 const headers=()=>csrf.value?{'X-CSRF-Token':csrf.value}:undefined
 return{
  publicList:(domain:ContentDomain,query?:Record<string,unknown>)=>$fetch<APIList<ContentRecord>>(`/api/v1/public/${domain}`,{query}),
  publicGet:(domain:ContentDomain,slug:string)=>$fetch<APIItem<ContentRecord>>(`/api/v1/public/${domain}/${slug}`),
  adminList:(domain:ContentDomain,query?:Record<string,unknown>)=>$fetch<APIList<ContentRecord>>(`/api/v1/admin/${domain}`,{query,credentials:'include'}),
  adminGet:(domain:ContentDomain,id:string)=>$fetch<APIItem<ContentRecord>>(`/api/v1/admin/${domain}/${id}`,{credentials:'include'}),
  create:(domain:ContentDomain,body:Partial<ContentRecord>)=>$fetch<APIItem<ContentRecord>>(`/api/v1/admin/${domain}`,{method:'POST',body,headers:headers(),credentials:'include'}),
  update:(domain:ContentDomain,id:string,body:Partial<ContentRecord>)=>$fetch<APIItem<ContentRecord>>(`/api/v1/admin/${domain}/${id}`,{method:'PATCH',body,headers:headers(),credentials:'include'}),
  state:(domain:ContentDomain,id:string,status:string,published_at?:string)=>$fetch(`/api/v1/admin/${domain}/${id}/state`,{method:'POST',body:{status,published_at},headers:headers(),credentials:'include'}),
  remove:(domain:ContentDomain,id:string)=>$fetch(`/api/v1/admin/${domain}/${id}`,{method:'DELETE',headers:headers(),credentials:'include'}),
  seo:(domain:ContentDomain,id:string,body:Record<string,unknown>)=>$fetch(`/api/v1/admin/${domain}/${id}/seo`,{method:'PUT',body,headers:headers(),credentials:'include'}),
  media:()=>$fetch<{data:Array<{id:string;original_filename:string;alt_text:string}>}>('/api/v1/admin/media',{credentials:'include'})
 }
}
