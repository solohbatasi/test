-- +goose Up
CREATE TYPE inquiry_status AS ENUM ('new','reviewing','contacted','qualified','closed','spam');
CREATE TYPE application_status AS ENUM ('submitted','reviewing','shortlisted','rejected','hired','withdrawn');

CREATE TABLE inquiries (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(), inquiry_type text NOT NULL CHECK(length(inquiry_type) BETWEEN 2 AND 60),
 full_name text NOT NULL, work_email citext NOT NULL, phone text, organization text, service_id uuid REFERENCES services(id) ON DELETE SET NULL,
 project_summary text NOT NULL, estimated_timeline text, budget_range text, consent boolean NOT NULL CHECK(consent),
 status inquiry_status NOT NULL DEFAULT 'new', source_page text, assigned_to uuid REFERENCES users(id) ON DELETE SET NULL,
 internal_notes text, ip_hash text NOT NULL, user_agent text, duplicate_key text NOT NULL,
 archived_at timestamptz, created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX inquiries_queue_idx ON inquiries(status,created_at DESC) WHERE archived_at IS NULL;
CREATE INDEX inquiries_assignee_idx ON inquiries(assigned_to,status) WHERE archived_at IS NULL;
CREATE UNIQUE INDEX inquiries_duplicate_idx ON inquiries(duplicate_key) WHERE created_at > '2020-01-01';

CREATE TABLE careers (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(), title text NOT NULL, slug citext NOT NULL UNIQUE, department text NOT NULL,
 location text NOT NULL, work_mode text NOT NULL CHECK(work_mode IN('remote','hybrid','onsite')),
 employment_type text NOT NULL CHECK(employment_type IN('full_time','part_time','contract','internship')),
 summary text NOT NULL, responsibilities text, requirements text NOT NULL, preferred_qualifications text,
 status content_status NOT NULL DEFAULT 'draft', published_at timestamptz, closes_at timestamptz,
 created_by uuid REFERENCES users(id), updated_by uuid REFERENCES users(id),
 created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(),
 CHECK(status NOT IN('published','scheduled') OR published_at IS NOT NULL)
);
CREATE INDEX careers_public_idx ON careers(published_at DESC) WHERE status IN('published','scheduled');

CREATE TABLE job_applications (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(), career_id uuid NOT NULL REFERENCES careers(id),
 full_name text NOT NULL, email citext NOT NULL, phone text, location text, portfolio_url text, github_url text, linkedin_url text,
 cover_message text NOT NULL, cv_media_id uuid NOT NULL REFERENCES media_assets(id), status application_status NOT NULL DEFAULT 'submitted',
 consent boolean NOT NULL CHECK(consent), ip_hash text NOT NULL, duplicate_key text NOT NULL,
 archived_at timestamptz, created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX applications_queue_idx ON job_applications(status,created_at DESC) WHERE archived_at IS NULL;
CREATE UNIQUE INDEX applications_duplicate_idx ON job_applications(duplicate_key) WHERE created_at > '2020-01-01';

ALTER TABLE media_assets ADD COLUMN IF NOT EXISTS visibility text NOT NULL DEFAULT 'public' CHECK(visibility IN('public','private'));
ALTER TABLE media_assets ADD COLUMN IF NOT EXISTS storage_driver text NOT NULL DEFAULT 'local';
ALTER TABLE media_assets ADD COLUMN IF NOT EXISTS storage_path text;
ALTER TABLE media_assets ADD COLUMN IF NOT EXISTS attribution text;
ALTER TABLE media_assets ADD COLUMN IF NOT EXISTS malware_scan_status text NOT NULL DEFAULT 'pending' CHECK(malware_scan_status IN('pending','clean','rejected','unavailable'));

ALTER TABLE site_settings ADD COLUMN IF NOT EXISTS is_secret boolean NOT NULL DEFAULT false;
INSERT INTO site_settings(key,value,value_type,is_public) VALUES
 ('microsoft_partner_verified','false','boolean',true),('microsoft_partner_name','null','string',false),
 ('microsoft_partner_badge','null','string',false),('microsoft_partner_url','null','string',false),
 ('inquiry_retention_days','730','number',false),('application_retention_days','730','number',false),
 ('company_email','""','string',true),('company_phone','""','string',true),('company_address','""','string',true),
 ('business_hours','""','string',true),('social_links','{}','json',true),('default_seo','{}','json',true),
 ('contact_recipients','[]','json',false),('footer_message','""','string',true),('logo','"/brand/kadi-labs-logo.png"','string',true),
 ('favicon','""','string',true),('analytics','{}','json',true)
ON CONFLICT DO NOTHING;

-- permissions for operational modules
INSERT INTO permissions(key,description)
SELECT p,p FROM unnest(ARRAY[
 'inquiries.view','inquiries.update','inquiries.export','inquiries.archive',
 'careers.view','careers.create','careers.update','careers.publish','careers.archive','careers.delete',
 'applications.view','applications.update','applications.archive','applications.download'
]) p ON CONFLICT(name) DO NOTHING;
INSERT INTO role_permissions(role_id,permission_id)
SELECT r.id,p.id FROM roles r CROSS JOIN permissions p WHERE r.key='super_administrator' ON CONFLICT DO NOTHING;

-- +goose Down
DELETE FROM site_settings WHERE key IN('inquiry_retention_days','application_retention_days','company_email','company_phone','company_address','business_hours','social_links','default_seo','contact_recipients','footer_message','logo','favicon','analytics');
ALTER TABLE site_settings DROP COLUMN IF EXISTS is_secret;
ALTER TABLE media_assets DROP COLUMN IF EXISTS malware_scan_status, DROP COLUMN IF EXISTS attribution, DROP COLUMN IF EXISTS storage_path, DROP COLUMN IF EXISTS storage_driver, DROP COLUMN IF EXISTS visibility;
DROP TABLE IF EXISTS job_applications;
DROP TABLE IF EXISTS careers;
DROP TABLE IF EXISTS inquiries;
DROP TYPE IF EXISTS application_status;
DROP TYPE IF EXISTS inquiry_status;
