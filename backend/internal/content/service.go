package content

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Domain string

const (
	Product       Domain = "products"
	ServiceDomain Domain = "services"
	Industry      Domain = "industries"
	CaseStudy     Domain = "case_studies"
)

var ErrNotFound = errors.New("content not found")

type Input struct {
	Name                string     `json:"name"`
	Title               string     `json:"title"`
	Slug                string     `json:"slug"`
	Eyebrow             string     `json:"eyebrow"`
	Summary             string     `json:"summary"`
	Body                string     `json:"body"`
	ProblemStatement    string     `json:"problem_statement"`
	SolutionOverview    string     `json:"solution_overview"`
	ExternalURL         *string    `json:"external_url"`
	ExternalURLLabel    *string    `json:"external_url_label"`
	ProblemsAddressed   string     `json:"problems_addressed"`
	DeliveryApproach    string     `json:"delivery_approach"`
	ClientName          *string    `json:"client_name"`
	ConfidentialClient  bool       `json:"confidential_client"`
	OwnershipStatement  string     `json:"ownership_statement"`
	Challenge           string     `json:"challenge"`
	Approach            string     `json:"approach"`
	Solution            string     `json:"solution"`
	ArchitectureSummary string     `json:"architecture_summary"`
	Outcomes            string     `json:"outcomes"`
	CoverMediaID        *string    `json:"cover_media_id"`
	Status              string     `json:"status"`
	IsFeatured          bool       `json:"is_featured"`
	SortOrder           int        `json:"sort_order"`
	PublishedAt         *time.Time `json:"published_at"`
	ServiceIDs          []string   `json:"service_ids"`
	IndustryIDs         []string   `json:"industry_ids"`
	TechnologyIDs       []string   `json:"technology_ids"`
}
type ListOptions struct {
	Page, PageSize int
	Search, Status string
	Featured       *bool
}
type Service struct{ pool *pgxpool.Pool }

func New(pool *pgxpool.Pool) *Service { return &Service{pool: pool} }
func validDomain(d Domain) bool {
	return d == Product || d == ServiceDomain || d == Industry || d == CaseStudy
}
func (s *Service) PublicList(ctx context.Context, d Domain, o ListOptions) ([]json.RawMessage, int, error) {
	if !validDomain(d) {
		return nil, 0, ErrNotFound
	}
	if o.Page < 1 {
		o.Page = 1
	}
	if o.PageSize < 1 || o.PageSize > 100 {
		o.PageSize = 20
	}
	q := fmt.Sprintf(`SELECT to_jsonb(t),count(*) OVER() FROM %s t WHERE status IN('published','scheduled') AND published_at<=now() AND ($1='' OR slug ILIKE '%%'||$1||'%%' OR summary ILIKE '%%'||$1||'%%') ORDER BY %s LIMIT $2 OFFSET $3`, d, orderFor(d))
	rows, e := s.pool.Query(ctx, q, o.Search, o.PageSize, (o.Page-1)*o.PageSize)
	if e != nil {
		return nil, 0, e
	}
	defer rows.Close()
	out := []json.RawMessage{}
	total := 0
	for rows.Next() {
		var r []byte
		if e = rows.Scan(&r, &total); e != nil {
			return nil, 0, e
		}
		out = append(out, r)
	}
	return out, total, rows.Err()
}
func (s *Service) PublicBySlug(ctx context.Context, d Domain, slug string) (json.RawMessage, error) {
	if !validDomain(d) {
		return nil, ErrNotFound
	}
	q := fmt.Sprintf(`SELECT (to_jsonb(t)-'created_by'-'updated_by')||%s FROM %s t WHERE slug=$1 AND status IN('published','scheduled') AND published_at<=now()`, extrasFor(d), d)
	var r []byte
	e := s.pool.QueryRow(ctx, q, slug).Scan(&r)
	if errors.Is(e, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return r, e
}
func (s *Service) AdminList(ctx context.Context, d Domain, o ListOptions) ([]json.RawMessage, int, error) {
	if !validDomain(d) {
		return nil, 0, ErrNotFound
	}
	if o.Page < 1 {
		o.Page = 1
	}
	if o.PageSize < 1 || o.PageSize > 100 {
		o.PageSize = 20
	}
	q := fmt.Sprintf(`SELECT to_jsonb(t),count(*) OVER() FROM %s t WHERE ($1='' OR status::text=$1) AND ($2='' OR slug ILIKE '%%'||$2||'%%' OR summary ILIKE '%%'||$2||'%%') ORDER BY updated_at DESC,id LIMIT $3 OFFSET $4`, d)
	rows, e := s.pool.Query(ctx, q, o.Status, o.Search, o.PageSize, (o.Page-1)*o.PageSize)
	if e != nil {
		return nil, 0, e
	}
	defer rows.Close()
	out := []json.RawMessage{}
	total := 0
	for rows.Next() {
		var r []byte
		if e = rows.Scan(&r, &total); e != nil {
			return nil, 0, e
		}
		out = append(out, r)
	}
	return out, total, rows.Err()
}
func (s *Service) AdminByID(ctx context.Context, d Domain, id string) (json.RawMessage, error) {
	if !validDomain(d) {
		return nil, ErrNotFound
	}
	q := fmt.Sprintf(`SELECT to_jsonb(t)||%s FROM %s t WHERE id=$1`, extrasFor(d), d)
	var r []byte
	e := s.pool.QueryRow(ctx, q, id).Scan(&r)
	if errors.Is(e, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return r, e
}
func (s *Service) Create(ctx context.Context, d Domain, in Input, actor string) (json.RawMessage, error) {
	tx, e := s.pool.Begin(ctx)
	if e != nil {
		return nil, e
	}
	defer tx.Rollback(ctx)
	id, e := insert(ctx, tx, d, in, actor)
	if e != nil {
		return nil, e
	}
	if e = syncRelations(ctx, tx, d, id, in); e != nil {
		return nil, e
	}
	if e = tx.Commit(ctx); e != nil {
		return nil, e
	}
	return s.AdminByID(ctx, d, id)
}
func (s *Service) Update(ctx context.Context, d Domain, id string, in Input, actor string) (json.RawMessage, error) {
	tx, e := s.pool.Begin(ctx)
	if e != nil {
		return nil, e
	}
	defer tx.Rollback(ctx)
	e = update(ctx, tx, d, id, in, actor)
	if e != nil {
		return nil, e
	}
	if e = syncRelations(ctx, tx, d, id, in); e != nil {
		return nil, e
	}
	if e = tx.Commit(ctx); e != nil {
		return nil, e
	}
	return s.AdminByID(ctx, d, id)
}
func (s *Service) SetState(ctx context.Context, d Domain, id, status string, at *time.Time, actor string) error {
	if !validDomain(d) {
		return ErrNotFound
	}
	if status == "published" && at == nil {
		now := time.Now().UTC()
		at = &now
	}
	q := fmt.Sprintf(`UPDATE %s SET status=$2,published_at=$3,updated_at=now()%s WHERE id=$1`, d, actorClause(d))
	if d == Industry {
		tag, e := s.pool.Exec(ctx, q, id, status, at)
		if e == nil && tag.RowsAffected() == 0 {
			return ErrNotFound
		}
		return e
	}
	tag, e := s.pool.Exec(ctx, q, id, status, at, actor)
	if e == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return e
}
func (s *Service) Delete(ctx context.Context, d Domain, id string) error {
	if !validDomain(d) {
		return ErrNotFound
	}
	q := fmt.Sprintf(`DELETE FROM %s WHERE id=$1 AND status='draft'`, d)
	tag, e := s.pool.Exec(ctx, q, id)
	if e == nil && tag.RowsAffected() == 0 {
		return errors.New("only draft content can be deleted")
	}
	return e
}
func (s *Service) Order(ctx context.Context, d Domain, id string, order int) error {
	if d == CaseStudy {
		return errors.New("case studies do not support manual ordering")
	}
	_, e := s.pool.Exec(ctx, fmt.Sprintf(`UPDATE %s SET sort_order=$2,updated_at=now() WHERE id=$1`, d), id, order)
	return e
}
func orderFor(d Domain) string {
	if d == CaseStudy {
		return "published_at DESC,id"
	}
	return "sort_order,id"
}
func actorClause(d Domain) string {
	if d == Industry {
		return ""
	}
	return ",updated_by=$4"
}
func extrasFor(d Domain) string {
	seo := `jsonb_build_object('seo',COALESCE((SELECT to_jsonb(sm)-'id'-'entity_type'-'entity_id'-'created_at'-'updated_at' FROM seo_metadata sm WHERE sm.entity_type='` + singular(d) + `' AND sm.entity_id=t.id),'{}'::jsonb))`
	switch d {
	case Product:
		return seo + `||jsonb_build_object('features',COALESCE((SELECT jsonb_agg(to_jsonb(f) ORDER BY f.sort_order,f.id) FROM product_features f WHERE f.product_id=t.id),'[]'::jsonb),'service_ids',COALESCE((SELECT jsonb_agg(service_id) FROM product_services WHERE product_id=t.id),'[]'::jsonb),'industry_ids',COALESCE((SELECT jsonb_agg(industry_id) FROM product_industries WHERE product_id=t.id),'[]'::jsonb))`
	case CaseStudy:
		return seo + `||jsonb_build_object('service_ids',COALESCE((SELECT jsonb_agg(service_id) FROM case_study_services WHERE case_study_id=t.id),'[]'::jsonb),'industry_ids',COALESCE((SELECT jsonb_agg(industry_id) FROM case_study_industries WHERE case_study_id=t.id),'[]'::jsonb),'technology_ids',COALESCE((SELECT jsonb_agg(technology_id) FROM case_study_technologies WHERE case_study_id=t.id),'[]'::jsonb))`
	default:
		return seo
	}
}
func singular(d Domain) string {
	if d == CaseStudy {
		return "case_study"
	}
	if d == Industry {
		return "industry"
	}
	return strings.TrimSuffix(string(d), "s")
}

type SEOInput struct {
	MetaTitle       string  `json:"meta_title"`
	MetaDescription string  `json:"meta_description"`
	CanonicalURL    *string `json:"canonical_url"`
	OGTitle         string  `json:"og_title"`
	OGDescription   string  `json:"og_description"`
	OGMediaID       *string `json:"og_media_id"`
	Noindex         bool    `json:"noindex"`
	Nofollow        bool    `json:"nofollow"`
}

func (s *Service) UpsertSEO(ctx context.Context, d Domain, id string, in SEOInput) error {
	if !validDomain(d) {
		return ErrNotFound
	}
	_, e := s.pool.Exec(ctx, `INSERT INTO seo_metadata(entity_type,entity_id,meta_title,meta_description,canonical_url,og_title,og_description,og_media_id,noindex,nofollow)VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)ON CONFLICT(entity_type,entity_id)DO UPDATE SET meta_title=EXCLUDED.meta_title,meta_description=EXCLUDED.meta_description,canonical_url=EXCLUDED.canonical_url,og_title=EXCLUDED.og_title,og_description=EXCLUDED.og_description,og_media_id=EXCLUDED.og_media_id,noindex=EXCLUDED.noindex,nofollow=EXCLUDED.nofollow,updated_at=now()`, singular(d), id, in.MetaTitle, in.MetaDescription, in.CanonicalURL, in.OGTitle, in.OGDescription, in.OGMediaID, in.Noindex, in.Nofollow)
	return e
}
func (s *Service) AttachMedia(ctx context.Context, d Domain, id, mediaID, role string, order int) error {
	if !validDomain(d) {
		return ErrNotFound
	}
	_, e := s.pool.Exec(ctx, `INSERT INTO media_attachments(media_id,entity_type,entity_id,role,sort_order)VALUES($1,$2,$3,$4,$5)ON CONFLICT(entity_type,entity_id,media_id,role)DO UPDATE SET sort_order=EXCLUDED.sort_order`, mediaID, singular(d), id, role, order)
	return e
}
func (s *Service) UpsertFeature(ctx context.Context, productID, id, title, description, icon string, order int) (string, error) {
	if id == "" {
		e := s.pool.QueryRow(ctx, `INSERT INTO product_features(product_id,title,description,icon,sort_order)VALUES($1,$2,$3,$4,$5)RETURNING id`, productID, title, description, icon, order).Scan(&id)
		return id, e
	}
	_, e := s.pool.Exec(ctx, `UPDATE product_features SET title=$3,description=$4,icon=$5,sort_order=$6,updated_at=now() WHERE id=$2 AND product_id=$1`, productID, id, title, description, icon, order)
	return id, e
}
func insert(ctx context.Context, tx pgx.Tx, d Domain, in Input, actor string) (string, error) {
	var id string
	var e error
	switch d {
	case Product:
		e = tx.QueryRow(ctx, `INSERT INTO products(name,slug,eyebrow,summary,body,problem_statement,solution_overview,external_url,external_url_label,cover_media_id,status,is_featured,sort_order,published_at,created_by,updated_by)VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$15)RETURNING id`, in.Name, in.Slug, in.Eyebrow, in.Summary, in.Body, in.ProblemStatement, in.SolutionOverview, in.ExternalURL, in.ExternalURLLabel, in.CoverMediaID, in.Status, in.IsFeatured, in.SortOrder, in.PublishedAt, actor).Scan(&id)
	case ServiceDomain:
		e = tx.QueryRow(ctx, `INSERT INTO services(name,slug,summary,body,problems_addressed,delivery_approach,cover_media_id,status,is_featured,sort_order,published_at,created_by,updated_by)VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$12)RETURNING id`, in.Name, in.Slug, in.Summary, in.Body, in.ProblemsAddressed, in.DeliveryApproach, in.CoverMediaID, in.Status, in.IsFeatured, in.SortOrder, in.PublishedAt, actor).Scan(&id)
	case Industry:
		e = tx.QueryRow(ctx, `INSERT INTO industries(name,slug,summary,body,cover_media_id,status,is_featured,sort_order,published_at)VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9)RETURNING id`, in.Name, in.Slug, in.Summary, in.Body, in.CoverMediaID, in.Status, in.IsFeatured, in.SortOrder, in.PublishedAt).Scan(&id)
	case CaseStudy:
		e = tx.QueryRow(ctx, `INSERT INTO case_studies(title,slug,summary,client_name,confidential_client,ownership_statement,challenge,approach,solution,architecture_summary,outcomes,cover_media_id,status,is_featured,published_at,created_by,updated_by)VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$16)RETURNING id`, in.Title, in.Slug, in.Summary, in.ClientName, in.ConfidentialClient, in.OwnershipStatement, in.Challenge, in.Approach, in.Solution, in.ArchitectureSummary, in.Outcomes, in.CoverMediaID, in.Status, in.IsFeatured, in.PublishedAt, actor).Scan(&id)
	default:
		e = ErrNotFound
	}
	return id, e
}
func update(ctx context.Context, tx pgx.Tx, d Domain, id string, in Input, actor string) error {
	var q string
	var args []any
	switch d {
	case Product:
		q = `UPDATE products SET name=$2,slug=$3,eyebrow=$4,summary=$5,body=$6,problem_statement=$7,solution_overview=$8,external_url=$9,external_url_label=$10,cover_media_id=$11,status=$12,is_featured=$13,sort_order=$14,published_at=$15,updated_by=$16,updated_at=now()WHERE id=$1`
		args = []any{id, in.Name, in.Slug, in.Eyebrow, in.Summary, in.Body, in.ProblemStatement, in.SolutionOverview, in.ExternalURL, in.ExternalURLLabel, in.CoverMediaID, in.Status, in.IsFeatured, in.SortOrder, in.PublishedAt, actor}
	case ServiceDomain:
		q = `UPDATE services SET name=$2,slug=$3,summary=$4,body=$5,problems_addressed=$6,delivery_approach=$7,cover_media_id=$8,status=$9,is_featured=$10,sort_order=$11,published_at=$12,updated_by=$13,updated_at=now()WHERE id=$1`
		args = []any{id, in.Name, in.Slug, in.Summary, in.Body, in.ProblemsAddressed, in.DeliveryApproach, in.CoverMediaID, in.Status, in.IsFeatured, in.SortOrder, in.PublishedAt, actor}
	case Industry:
		q = `UPDATE industries SET name=$2,slug=$3,summary=$4,body=$5,cover_media_id=$6,status=$7,is_featured=$8,sort_order=$9,published_at=$10,updated_at=now()WHERE id=$1`
		args = []any{id, in.Name, in.Slug, in.Summary, in.Body, in.CoverMediaID, in.Status, in.IsFeatured, in.SortOrder, in.PublishedAt}
	case CaseStudy:
		q = `UPDATE case_studies SET title=$2,slug=$3,summary=$4,client_name=$5,confidential_client=$6,ownership_statement=$7,challenge=$8,approach=$9,solution=$10,architecture_summary=$11,outcomes=$12,cover_media_id=$13,status=$14,is_featured=$15,published_at=$16,updated_by=$17,updated_at=now()WHERE id=$1`
		args = []any{id, in.Title, in.Slug, in.Summary, in.ClientName, in.ConfidentialClient, in.OwnershipStatement, in.Challenge, in.Approach, in.Solution, in.ArchitectureSummary, in.Outcomes, in.CoverMediaID, in.Status, in.IsFeatured, in.PublishedAt, actor}
	default:
		return ErrNotFound
	}
	tag, e := tx.Exec(ctx, q, args...)
	if e == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return e
}
func syncRelations(ctx context.Context, tx pgx.Tx, d Domain, id string, in Input) error {
	pairs := []struct {
		table, left, right string
		ids                []string
	}{}
	if d == Product {
		pairs = []struct {
			table, left, right string
			ids                []string
		}{{"product_services", "product_id", "service_id", in.ServiceIDs}, {"product_industries", "product_id", "industry_id", in.IndustryIDs}}
	}
	if d == CaseStudy {
		pairs = []struct {
			table, left, right string
			ids                []string
		}{{"case_study_services", "case_study_id", "service_id", in.ServiceIDs}, {"case_study_industries", "case_study_id", "industry_id", in.IndustryIDs}, {"case_study_technologies", "case_study_id", "technology_id", in.TechnologyIDs}}
	}
	for _, p := range pairs {
		if _, e := tx.Exec(ctx, fmt.Sprintf(`DELETE FROM %s WHERE %s=$1`, p.table, p.left), id); e != nil {
			return e
		}
		for _, rid := range p.ids {
			if _, e := tx.Exec(ctx, fmt.Sprintf(`INSERT INTO %s(%s,%s)VALUES($1,$2)`, p.table, p.left, p.right), id, rid); e != nil {
				return e
			}
		}
	}
	return nil
}
func Slug(value string) string {
	v := strings.ToLower(strings.TrimSpace(value))
	v = strings.Trim(strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			return r
		}
		return '-'
	}, v), "-")
	for strings.Contains(v, "--") {
		v = strings.ReplaceAll(v, "--", "-")
	}
	return v
}
func PubliclyVisible(status string, publishedAt *time.Time, now time.Time) bool {
	return (status == "published" || status == "scheduled") && publishedAt != nil && !publishedAt.After(now)
}
func (s *Service) ListMedia(ctx context.Context, limit, offset int) ([]json.RawMessage, error) {
	rows, e := s.pool.Query(ctx, `SELECT to_jsonb(m) FROM media_assets m ORDER BY created_at DESC,id LIMIT $1 OFFSET $2`, limit, offset)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []json.RawMessage{}
	for rows.Next() {
		var r []byte
		if e = rows.Scan(&r); e != nil {
			return nil, e
		}
		out = append(out, r)
	}
	return out, rows.Err()
}
func (s *Service) CreateMedia(ctx context.Context, key, name, mime string, size int64, alt, caption, actor string) (json.RawMessage, error) {
	var r []byte
	e := s.pool.QueryRow(ctx, `WITH inserted AS(INSERT INTO media_assets(storage_key,original_filename,mime_type,byte_size,alt_text,caption,uploaded_by)VALUES($1,$2,$3,$4,$5,$6,$7)RETURNING *)SELECT to_jsonb(inserted)FROM inserted`, key, name, mime, size, alt, caption, actor).Scan(&r)
	return r, e
}
func (s *Service) ListTechnologies(ctx context.Context) ([]json.RawMessage, error) {
	rows, e := s.pool.Query(ctx, `SELECT to_jsonb(t)FROM technologies t ORDER BY sort_order,name`)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []json.RawMessage{}
	for rows.Next() {
		var r []byte
		if e = rows.Scan(&r); e != nil {
			return nil, e
		}
		out = append(out, r)
	}
	return out, rows.Err()
}
func (s *Service) CreateTechnology(ctx context.Context, name, slug, description string, order int) (json.RawMessage, error) {
	var r []byte
	e := s.pool.QueryRow(ctx, `WITH inserted AS(INSERT INTO technologies(name,slug,description,sort_order)VALUES($1,$2,$3,$4)RETURNING *)SELECT to_jsonb(inserted)FROM inserted`, name, Slug(slug), description, order).Scan(&r)
	return r, e
}
