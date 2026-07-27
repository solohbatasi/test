-- name: ListPublishedProducts :many
SELECT id,name,slug,eyebrow,summary,body,problem_statement,solution_overview,external_url,external_url_label,cover_media_id,status,is_featured,sort_order,published_at,created_by,updated_by,created_at,updated_at
FROM products WHERE status IN ('published','scheduled') AND published_at<=now()
ORDER BY sort_order,id LIMIT $1 OFFSET $2;
-- name: GetPublishedProduct :one
SELECT id,name,slug,eyebrow,summary,body,problem_statement,solution_overview,external_url,external_url_label,cover_media_id,status,is_featured,sort_order,published_at,created_by,updated_by,created_at,updated_at
FROM products WHERE slug=$1 AND status IN ('published','scheduled') AND published_at<=now();
-- name: ListProductFeatures :many
SELECT id,product_id,title,description,icon,sort_order,created_at,updated_at FROM product_features WHERE product_id=$1 ORDER BY sort_order,id;
-- name: ListPublishedServices :many
SELECT id,name,slug,summary,body,problems_addressed,delivery_approach,cover_media_id,status,is_featured,sort_order,published_at,created_by,updated_by,created_at,updated_at
FROM services WHERE status IN ('published','scheduled') AND published_at<=now() ORDER BY sort_order,id LIMIT $1 OFFSET $2;
-- name: ListPublishedIndustries :many
SELECT id,name,slug,summary,body,cover_media_id,status,is_featured,sort_order,published_at,created_at,updated_at
FROM industries WHERE status IN ('published','scheduled') AND published_at<=now() ORDER BY sort_order,id LIMIT $1 OFFSET $2;
-- name: ListPublishedCaseStudies :many
SELECT id,title,slug,summary,client_name,confidential_client,ownership_statement,challenge,approach,solution,architecture_summary,outcomes,cover_media_id,status,is_featured,published_at,created_by,updated_by,created_at,updated_at
FROM case_studies WHERE status IN ('published','scheduled') AND published_at<=now() ORDER BY published_at DESC,id LIMIT $1 OFFSET $2;
-- name: GetSEOMetadata :one
SELECT meta_title,meta_description,canonical_url,og_title,og_description,og_media_id,noindex,nofollow
FROM seo_metadata WHERE entity_type=$1 AND entity_id=$2;
-- name: ListTechnologies :many
SELECT id,name,slug,description,sort_order,created_at,updated_at FROM technologies ORDER BY sort_order,name LIMIT $1 OFFSET $2;
-- name: ListMediaAssets :many
SELECT id,storage_key,original_filename,mime_type,byte_size,width,height,alt_text,caption,uploaded_by,created_at,updated_at
FROM media_assets ORDER BY created_at DESC,id LIMIT $1 OFFSET $2;
