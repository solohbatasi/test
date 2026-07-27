package careers

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/mail"
	"path/filepath"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/kadilabs/kadi-labs/backend/internal/storage"
)

const MaxCVBytes int64 = 5 << 20

var allowed = map[string]string{"application/pdf": ".pdf", "application/vnd.openxmlformats-officedocument.wordprocessingml.document": ".docx"}

type Service struct {
	db             *pgxpool.Pool
	store          storage.Store
	scanner        storage.Scanner
	secret, driver string
}

func New(db *pgxpool.Pool, store storage.Store, scan storage.Scanner, secret, driver string) *Service {
	return &Service{db: db, store: store, scanner: scan, secret: secret, driver: driver}
}
func (s *Service) PublicList(ctx context.Context) ([]json.RawMessage, error) {
	return s.list(ctx, `SELECT to_jsonb(c)-'created_by'-'updated_by' FROM careers c WHERE status IN('published','scheduled')AND published_at<=now()AND(closes_at IS NULL OR closes_at>now())ORDER BY published_at DESC,id`)
}
func (s *Service) list(ctx context.Context, query string, args ...any) ([]json.RawMessage, error) {
	rows, err := s.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []json.RawMessage{}
	for rows.Next() {
		var b []byte
		if err = rows.Scan(&b); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}
func (s *Service) PublicGet(ctx context.Context, slug string) (json.RawMessage, error) {
	var b []byte
	err := s.db.QueryRow(ctx, `SELECT to_jsonb(c)-'created_by'-'updated_by' FROM careers c WHERE slug=$1 AND status IN('published','scheduled')AND published_at<=now()AND(closes_at IS NULL OR closes_at>now())`, slug).Scan(&b)
	return b, err
}

type Application struct {
	FullName, Email, Phone, Location, PortfolioURL, GitHubURL, LinkedInURL, CoverMessage string
	Consent                                                                              bool
}
type CareerInput struct {
	Title                   string     `json:"title"`
	Slug                    string     `json:"slug"`
	Department              string     `json:"department"`
	Location                string     `json:"location"`
	WorkMode                string     `json:"work_mode"`
	EmploymentType          string     `json:"employment_type"`
	Summary                 string     `json:"summary"`
	Responsibilities        string     `json:"responsibilities"`
	Requirements            string     `json:"requirements"`
	PreferredQualifications string     `json:"preferred_qualifications"`
	Status                  string     `json:"status"`
	PublishedAt             *time.Time `json:"published_at"`
	ClosesAt                *time.Time `json:"closes_at"`
}

func (s *Service) AdminList(ctx context.Context) ([]json.RawMessage, error) {
	return s.list(ctx, `SELECT to_jsonb(c)FROM careers c ORDER BY created_at DESC LIMIT 100`)
}
func (s *Service) Save(ctx context.Context, id string, in CareerInput, actor string) (string, error) {
	in.Title = strings.TrimSpace(in.Title)
	in.Slug = slug(in.Slug)
	if in.Title == "" || in.Slug == "" || len(strings.TrimSpace(in.Summary)) < 10 || len(strings.TrimSpace(in.Requirements)) < 10 {
		return "", errors.New("validation")
	}
	if id == "" {
		err := s.db.QueryRow(ctx, `INSERT INTO careers(title,slug,department,location,work_mode,employment_type,summary,responsibilities,requirements,preferred_qualifications,status,published_at,closes_at,created_by,updated_by)VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$14)RETURNING id`, in.Title, in.Slug, in.Department, in.Location, in.WorkMode, in.EmploymentType, in.Summary, in.Responsibilities, in.Requirements, in.PreferredQualifications, in.Status, in.PublishedAt, in.ClosesAt, actor).Scan(&id)
		return id, err
	}
	tag, err := s.db.Exec(ctx, `UPDATE careers SET title=$2,slug=$3,department=$4,location=$5,work_mode=$6,employment_type=$7,summary=$8,responsibilities=$9,requirements=$10,preferred_qualifications=$11,status=$12,published_at=$13,closes_at=$14,updated_by=$15,updated_at=now()WHERE id=$1`, id, in.Title, in.Slug, in.Department, in.Location, in.WorkMode, in.EmploymentType, in.Summary, in.Responsibilities, in.Requirements, in.PreferredQualifications, in.Status, in.PublishedAt, in.ClosesAt, actor)
	if err == nil && tag.RowsAffected() == 0 {
		return "", errors.New("not found")
	}
	return id, err
}
func (s *Service) Apply(ctx context.Context, careerID string, a Application, file *multipart.FileHeader, ip string) (string, error) {
	a.Email = strings.ToLower(strings.TrimSpace(a.Email))
	if _, err := mail.ParseAddress(a.Email); err != nil || len(strings.TrimSpace(a.FullName)) < 2 || len(strings.TrimSpace(a.CoverMessage)) < 20 || !a.Consent || file == nil || file.Size > MaxCVBytes {
		return "", errors.New("validation")
	}
	f, err := file.Open()
	if err != nil {
		return "", err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, MaxCVBytes+1))
	if err != nil || int64(len(data)) > MaxCVBytes {
		return "", errors.New("invalid file")
	}
	mime := http.DetectContentType(data)
	ext, ok := allowed[mime]
	if !ok {
		return "", errors.New("invalid file type")
	}
	if err = s.scanner.Scan(ctx, bytes.NewReader(data)); err != nil {
		return "", errors.New("file rejected")
	}
	key, err := storage.RandomKey("private/cv", ext)
	if err != nil {
		return "", err
	}
	if err = s.store.Put(ctx, key, bytes.NewReader(data)); err != nil {
		return "", err
	}
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)
	var mediaID, id string
	err = tx.QueryRow(ctx, `INSERT INTO media_assets(storage_key,original_filename,mime_type,byte_size,visibility,storage_driver,storage_path,malware_scan_status)VALUES($1,$2,$3,$4,'private',$5,$1,'clean')RETURNING id`, key, filepath.Base(file.Filename), mime, len(data), s.driver).Scan(&mediaID)
	if err == nil {
		bucket := time.Now().UTC().Format("20060102")
		d := sha256.Sum256([]byte(s.secret + "|" + careerID + "|" + a.Email + "|" + bucket))
		err = tx.QueryRow(ctx, `INSERT INTO job_applications(career_id,full_name,email,phone,location,portfolio_url,github_url,linkedin_url,cover_message,cv_media_id,consent,ip_hash,duplicate_key)SELECT $1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13 WHERE EXISTS(SELECT 1 FROM careers WHERE id=$1 AND status IN('published','scheduled')AND published_at<=now()AND(closes_at IS NULL OR closes_at>now()))RETURNING id`, careerID, strings.TrimSpace(a.FullName), a.Email, null(a.Phone), null(a.Location), safeURL(a.PortfolioURL), safeURL(a.GitHubURL), safeURL(a.LinkedInURL), strings.TrimSpace(a.CoverMessage), mediaID, a.Consent, hash(s.secret, ip), hex.EncodeToString(d[:])).Scan(&id)
	}
	if err != nil {
		_ = s.store.Delete(ctx, key)
		return "", err
	}
	if err = tx.Commit(ctx); err != nil {
		_ = s.store.Delete(ctx, key)
		return "", err
	}
	return id, nil
}
func (s *Service) ListApplications(ctx context.Context, status string) ([]json.RawMessage, error) {
	return s.list(ctx, `SELECT (to_jsonb(a)-'ip_hash'-'duplicate_key')||jsonb_build_object('career_title',c.title)FROM job_applications a JOIN careers c ON c.id=a.career_id WHERE a.archived_at IS NULL AND($1=''OR a.status::text=$1)ORDER BY a.created_at DESC LIMIT 100`, status)
}
func (s *Service) UpdateApplication(ctx context.Context, id, status string, archive bool) error {
	allowed := map[string]bool{"submitted": true, "reviewing": true, "shortlisted": true, "rejected": true, "hired": true, "withdrawn": true}
	if status != "" && !allowed[status] {
		return errors.New("validation")
	}
	tag, err := s.db.Exec(ctx, `UPDATE job_applications SET status=COALESCE(NULLIF($2,''),status)::application_status,archived_at=CASE WHEN $3 THEN now()ELSE archived_at END,updated_at=now()WHERE id=$1`, id, status, archive)
	if err == nil && tag.RowsAffected() == 0 {
		return errors.New("not found")
	}
	return err
}
func (s *Service) OpenCV(ctx context.Context, id string) (io.ReadCloser, string, string, error) {
	var key, mime, name string
	err := s.db.QueryRow(ctx, `SELECT m.storage_key,m.mime_type,m.original_filename FROM job_applications a JOIN media_assets m ON m.id=a.cv_media_id WHERE a.id=$1 AND m.visibility='private'`, id).Scan(&key, &mime, &name)
	if err != nil {
		return nil, "", "", err
	}
	r, err := s.store.Open(ctx, key)
	return r, mime, name, err
}
func (s *Service) CleanupRetention(ctx context.Context) (int, error) {
	rows, err := s.db.Query(ctx, `WITH expired AS(DELETE FROM job_applications WHERE created_at < now()-(COALESCE((SELECT (value#>>'{}')::int FROM site_settings WHERE key='application_retention_days'),730)*interval '1 day')RETURNING cv_media_id)DELETE FROM media_assets m USING expired e WHERE m.id=e.cv_media_id RETURNING m.storage_key`)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	count := 0
	for rows.Next() {
		var key string
		if err = rows.Scan(&key); err != nil {
			return count, err
		}
		_ = s.store.Delete(ctx, key)
		count++
	}
	return count, rows.Err()
}
func safeURL(v string) any {
	v = strings.TrimSpace(v)
	if v == "" || !strings.HasPrefix(v, "https://") {
		return nil
	}
	return v
}
func hash(secret, v string) string {
	h := sha256.Sum256([]byte(secret + "|" + v))
	return hex.EncodeToString(h[:])
}
func null(v string) any {
	v = strings.TrimSpace(v)
	if v == "" {
		return nil
	}
	return v
}
func slug(v string) string {
	v = strings.ToLower(strings.TrimSpace(v))
	var b strings.Builder
	dash := false
	for _, r := range v {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			b.WriteRune(r)
			dash = false
		} else if !dash && b.Len() > 0 {
			b.WriteByte('-')
			dash = true
		}
	}
	return strings.Trim(b.String(), "-")
}
