# Content management

Products, Services, Industries, and Case Studies use explicit PostgreSQL tables and a shared publishing service. Public reads require `status IN ('published','scheduled')` and `published_at <= now()`. Archived and draft records are never returned publicly.

Administration routes require the corresponding `domain.action` permission and CSRF validation. Create/update requests use dedicated HTTP DTOs; table selection is restricted to a compile-time domain allowlist. Product and case-study relation replacements execute in the same transaction as the main record update, so invalid related UUIDs roll the entire change back.

Only drafts can be permanently deleted. Published content should be archived. Slugs are unique at the database layer. A `23505` constraint error becomes a safe conflict response.

SEO metadata is stored separately and returned with detail responses. Media metadata is relational; binaries remain the responsibility of the configured storage adapter. `media_attachments` permits cover, gallery, screenshot, and architecture roles without embedding storage details in content tables.

The development seed publishes only confirmed PulseTik Africa facts and approved service/experience wording. The Kadi Developer Payment Gateway and unverified case studies remain drafts.
