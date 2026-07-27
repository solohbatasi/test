-- +goose Up
CREATE TYPE content_status AS ENUM ('draft','scheduled','published','archived');

CREATE TABLE media_assets (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(), storage_key text NOT NULL UNIQUE,
 original_filename text NOT NULL, mime_type text NOT NULL, byte_size bigint NOT NULL CHECK(byte_size>=0),
 width integer, height integer, alt_text text NOT NULL DEFAULT '', caption text NOT NULL DEFAULT '',
 uploaded_by uuid REFERENCES users(id) ON DELETE SET NULL,
 created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE technologies (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(), name text NOT NULL UNIQUE, slug text NOT NULL UNIQUE,
 description text NOT NULL DEFAULT '', sort_order integer NOT NULL DEFAULT 0,
 created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE products (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(), name text NOT NULL, slug text NOT NULL UNIQUE,
 eyebrow text NOT NULL DEFAULT '', summary text NOT NULL, body text NOT NULL DEFAULT '',
 problem_statement text NOT NULL DEFAULT '', solution_overview text NOT NULL DEFAULT '',
 external_url text, external_url_label text, cover_media_id uuid REFERENCES media_assets(id) ON DELETE SET NULL,
 status content_status NOT NULL DEFAULT 'draft', is_featured boolean NOT NULL DEFAULT false,
 sort_order integer NOT NULL DEFAULT 0, published_at timestamptz,
 created_by uuid REFERENCES users(id) ON DELETE SET NULL, updated_by uuid REFERENCES users(id) ON DELETE SET NULL,
 created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(),
 CHECK(status NOT IN ('published','scheduled') OR published_at IS NOT NULL)
);
CREATE INDEX products_public_idx ON products(sort_order,id) WHERE status IN ('published','scheduled');

CREATE TABLE product_features (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(), product_id uuid NOT NULL REFERENCES products(id) ON DELETE CASCADE,
 title text NOT NULL, description text NOT NULL, icon text NOT NULL DEFAULT '', sort_order integer NOT NULL DEFAULT 0,
 created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX product_features_order_idx ON product_features(product_id,sort_order,id);

CREATE TABLE services (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(), name text NOT NULL, slug text NOT NULL UNIQUE,
 summary text NOT NULL, body text NOT NULL DEFAULT '', problems_addressed text NOT NULL DEFAULT '',
 delivery_approach text NOT NULL DEFAULT '', cover_media_id uuid REFERENCES media_assets(id) ON DELETE SET NULL,
 status content_status NOT NULL DEFAULT 'draft', is_featured boolean NOT NULL DEFAULT false,
 sort_order integer NOT NULL DEFAULT 0, published_at timestamptz,
 created_by uuid REFERENCES users(id) ON DELETE SET NULL, updated_by uuid REFERENCES users(id) ON DELETE SET NULL,
 created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(),
 CHECK(status NOT IN ('published','scheduled') OR published_at IS NOT NULL)
);
CREATE INDEX services_public_idx ON services(sort_order,id) WHERE status IN ('published','scheduled');

CREATE TABLE industries (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(), name text NOT NULL, slug text NOT NULL UNIQUE,
 summary text NOT NULL, body text NOT NULL DEFAULT '', cover_media_id uuid REFERENCES media_assets(id) ON DELETE SET NULL,
 status content_status NOT NULL DEFAULT 'draft', is_featured boolean NOT NULL DEFAULT false,
 sort_order integer NOT NULL DEFAULT 0, published_at timestamptz,
 created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(),
 CHECK(status NOT IN ('published','scheduled') OR published_at IS NOT NULL)
);
CREATE INDEX industries_public_idx ON industries(sort_order,id) WHERE status IN ('published','scheduled');

CREATE TABLE case_studies (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(), title text NOT NULL, slug text NOT NULL UNIQUE,
 summary text NOT NULL, client_name text, confidential_client boolean NOT NULL DEFAULT false,
 ownership_statement text NOT NULL DEFAULT '', challenge text NOT NULL DEFAULT '', approach text NOT NULL DEFAULT '',
 solution text NOT NULL DEFAULT '', architecture_summary text NOT NULL DEFAULT '', outcomes text NOT NULL DEFAULT '',
 cover_media_id uuid REFERENCES media_assets(id) ON DELETE SET NULL,
 status content_status NOT NULL DEFAULT 'draft', is_featured boolean NOT NULL DEFAULT false, published_at timestamptz,
 created_by uuid REFERENCES users(id) ON DELETE SET NULL, updated_by uuid REFERENCES users(id) ON DELETE SET NULL,
 created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(),
 CHECK(status NOT IN ('published','scheduled') OR published_at IS NOT NULL)
);
CREATE INDEX case_studies_public_idx ON case_studies(published_at DESC,id) WHERE status IN ('published','scheduled');

CREATE TABLE product_services(product_id uuid REFERENCES products(id) ON DELETE CASCADE,service_id uuid REFERENCES services(id) ON DELETE CASCADE,PRIMARY KEY(product_id,service_id));
CREATE TABLE product_industries(product_id uuid REFERENCES products(id) ON DELETE CASCADE,industry_id uuid REFERENCES industries(id) ON DELETE CASCADE,PRIMARY KEY(product_id,industry_id));
CREATE TABLE case_study_services(case_study_id uuid REFERENCES case_studies(id) ON DELETE CASCADE,service_id uuid REFERENCES services(id) ON DELETE CASCADE,PRIMARY KEY(case_study_id,service_id));
CREATE TABLE case_study_industries(case_study_id uuid REFERENCES case_studies(id) ON DELETE CASCADE,industry_id uuid REFERENCES industries(id) ON DELETE CASCADE,PRIMARY KEY(case_study_id,industry_id));
CREATE TABLE case_study_technologies(case_study_id uuid REFERENCES case_studies(id) ON DELETE CASCADE,technology_id uuid REFERENCES technologies(id) ON DELETE CASCADE,PRIMARY KEY(case_study_id,technology_id));

CREATE TABLE media_attachments (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(), media_id uuid NOT NULL REFERENCES media_assets(id) ON DELETE CASCADE,
 entity_type text NOT NULL CHECK(entity_type IN ('product','service','industry','case_study')),
 entity_id uuid NOT NULL, role text NOT NULL DEFAULT 'gallery', sort_order integer NOT NULL DEFAULT 0,
 created_at timestamptz NOT NULL DEFAULT now(), UNIQUE(entity_type,entity_id,media_id,role)
);
CREATE INDEX media_attachments_entity_idx ON media_attachments(entity_type,entity_id,sort_order,id);

CREATE TABLE seo_metadata (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(), entity_type text NOT NULL CHECK(entity_type IN ('product','service','industry','case_study')),
 entity_id uuid NOT NULL, meta_title text NOT NULL DEFAULT '', meta_description text NOT NULL DEFAULT '',
 canonical_url text, og_title text NOT NULL DEFAULT '', og_description text NOT NULL DEFAULT '',
 og_media_id uuid REFERENCES media_assets(id) ON DELETE SET NULL, noindex boolean NOT NULL DEFAULT false,
 nofollow boolean NOT NULL DEFAULT false, created_at timestamptz NOT NULL DEFAULT now(),
 updated_at timestamptz NOT NULL DEFAULT now(), UNIQUE(entity_type,entity_id)
);

INSERT INTO products(name,slug,eyebrow,summary,body,solution_overview,external_url,external_url_label,status,is_featured,sort_order,published_at)
VALUES ('PulseTik Africa','pulsetik-africa','Audience engagement and event operations',
'A platform for event discovery, ticketing, contests, digital voting, nominee management, M-Pesa payment collection, organizer dashboards, transaction reporting and audience engagement.',
'PulseTik Africa brings participation, payments and organizer operations into one focused platform.',
'Event discovery, ticketing, contests, digital voting, nominee management, payment collection, organizer dashboards and reporting.',
'https://pulsetikafrica.com','Visit PulseTik Africa','published',true,1,now()),
('Kadi Developer Payment Gateway','kadi-developer-payment-gateway','Developer payment infrastructure',
'An editable product concept for dependable payment integrations. Capabilities remain subject to administrator approval.',
'','Potential areas include M-Pesa initiation, callback handling, transaction tracking, reconciliation, API integrations, idempotent processing and audit history.',
NULL,NULL,'draft',false,2,NULL);

INSERT INTO product_features(product_id,title,description,sort_order)
SELECT p.id,v.title,v.description,v.ord FROM products p CROSS JOIN (VALUES
('Event discovery','Help audiences find relevant events and participation opportunities.',1),
('Ticketing','Support digital ticket sales and event access workflows.',2),
('Digital voting and contests','Manage nominees, contests and audience participation.',3),
('M-Pesa payment collection','Collect payments through approved M-Pesa workflows.',4),
('Organizer dashboards','Give organizers tools to manage events and participation.',5),
('Transaction reporting','Provide clear operational and transaction records.',6)
)v(title,description,ord) WHERE p.slug='pulsetik-africa';

INSERT INTO services(name,slug,summary,status,is_featured,sort_order,published_at) VALUES
('Custom Software Engineering','custom-software-engineering','Purpose-built platforms for complex workflows and long-term operations.','published',true,1,now()),
('Enterprise Systems','enterprise-systems','Systems connecting departments, data and critical processes.','published',true,2,now()),
('Product Design and Development','product-design-and-development','Product thinking, experience design and engineering from concept to production.','published',true,3,now()),
('Digital Payments and Integrations','digital-payments-and-integrations','Secure collection, reconciliation and payment integration workflows.','published',true,4,now()),
('Cloud, Infrastructure and DevOps','cloud-infrastructure-and-devops','Practical infrastructure and delivery automation for resilient software.','published',true,5,now()),
('Data, Reporting and Analytics','data-reporting-and-analytics','Operational reporting and decision-support capabilities.','published',true,6,now()),
('API and Systems Integration','api-and-systems-integration','Interfaces that connect platforms into dependable ecosystems.','published',true,7,now()),
('Modernization and Technical Support','modernization-and-technical-support','Sustainable modernization and production support for important systems.','published',true,8,now());

INSERT INTO case_studies(title,slug,summary,ownership_statement,status,is_featured,published_at) VALUES
('PulseTik Africa','pulsetik-africa','Product engineering for event discovery, ticketing, voting, contests, payments and organizer operations.','A Kadi Labs product.','published',true,now()),
('Water billing and revenue management','water-billing-and-revenue-management','Delivery experience supporting utility billing, collections and revenue operations.','Selected delivery experience from the Kadi Labs engineering team.','published',false,now()),
('Government early-warning and incident response','government-early-warning-and-incident-response','Delivery experience for reporting, escalation and coordinated response workflows.','Selected delivery experience from the Kadi Labs engineering team.','published',false,now()),
('Smart parking and municipal revenue','smart-parking-and-municipal-revenue','Delivery experience connecting parking operations and municipal revenue workflows.','Selected delivery experience from the Kadi Labs engineering team.','published',false,now()),
('County digital revenue platform','county-digital-revenue-platform','Delivery experience across digital collection and county revenue workflows.','Selected delivery experience from the Kadi Labs engineering team.','draft',false,NULL),
('Education management platforms','education-management-platforms','Delivery experience supporting education administration and institutional operations.','Selected delivery experience from the Kadi Labs engineering team.','draft',false,NULL),
('Enterprise inventory, POS and operations','enterprise-inventory-pos-and-operations','Delivery experience across inventory, point-of-sale and business operations.','Selected delivery experience from the Kadi Labs engineering team.','draft',false,NULL);

-- +goose Down
DROP TABLE IF EXISTS seo_metadata,media_attachments,case_study_technologies,case_study_industries,case_study_services,product_industries,product_services,product_features,case_studies,industries,services,products,technologies,media_assets;
DROP TYPE IF EXISTS content_status;
