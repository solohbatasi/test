export type ContentStatus='draft'|'scheduled'|'published'|'archived'
export interface ContentRecord{
 id:string;name?:string;title?:string;slug:string;eyebrow?:string;summary:string;body?:string;status:ContentStatus;is_featured:boolean;sort_order?:number;published_at?:string
 problem_statement?:string;solution_overview?:string;external_url?:string;external_url_label?:string;cover_media_id?:string
 problems_addressed?:string;delivery_approach?:string;ownership_statement?:string;challenge?:string;approach?:string;solution?:string;architecture_summary?:string;outcomes?:string
 seo?:{meta_title?:string;meta_description?:string;canonical_url?:string;og_title?:string;og_description?:string;noindex?:boolean;nofollow?:boolean}
}
export interface APIList<T>{data:T[];meta:{page:number;page_size:number;total:number;total_pages:number};request_id:string}
export interface APIItem<T>{data:T;request_id:string}
export const contentDomains={
 products:{label:'Products',singular:'Product',permission:'products'},
 services:{label:'Services',singular:'Service',permission:'services'},
 industries:{label:'Industries',singular:'Industry',permission:'industries'},
 'case-studies':{label:'Case Studies',singular:'Case Study',permission:'case_studies'}
} as const
export type ContentDomain=keyof typeof contentDomains
