package inquiries

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/mail"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/kadilabs/kadi-labs/backend/internal/mailer"
)

var ErrDuplicate = errors.New("duplicate inquiry")

type Input struct {
	InquiryType       string  `json:"inquiry_type"`
	FullName          string  `json:"full_name"`
	WorkEmail         string  `json:"work_email"`
	Phone             string  `json:"phone"`
	Organization      string  `json:"organization"`
	ServiceID         *string `json:"service_id"`
	ProjectSummary    string  `json:"project_summary"`
	EstimatedTimeline string  `json:"estimated_timeline"`
	BudgetRange       string  `json:"budget_range"`
	Consent           bool    `json:"consent"`
	SourcePage        string  `json:"source_page"`
	Website           string  `json:"website"`
}
type Service struct {
	db         *pgxpool.Pool
	mail       mailer.Sender
	logger     *slog.Logger
	recipients []string
	hashSecret string
}

func New(db *pgxpool.Pool, m mailer.Sender, l *slog.Logger, recipients []string, secret string) *Service {
	return &Service{db: db, mail: m, logger: l, recipients: recipients, hashSecret: secret}
}
func normalize(in *Input) {
	in.FullName = strings.TrimSpace(in.FullName)
	in.WorkEmail = strings.ToLower(strings.TrimSpace(in.WorkEmail))
	in.Phone = strings.TrimSpace(in.Phone)
	in.Organization = strings.TrimSpace(in.Organization)
	in.ProjectSummary = strings.TrimSpace(in.ProjectSummary)
	in.SourcePage = strings.TrimSpace(in.SourcePage)
}
func (s *Service) Create(ctx context.Context, in Input, ip, ua string) (string, error) {
	normalize(&in)
	if in.Website != "" {
		return "", ErrDuplicate
	}
	if _, e := mail.ParseAddress(in.WorkEmail); e != nil || len(in.FullName) < 2 || len(in.ProjectSummary) < 20 || len(in.ProjectSummary) > 10000 || !in.Consent {
		return "", errors.New("validation")
	}
	bucket := time.Now().UTC().Format("2006010215")
	dup := hash(s.hashSecret, in.WorkEmail+"|"+in.ProjectSummary+"|"+bucket)
	var id string
	e := s.db.QueryRow(ctx, `INSERT INTO inquiries(inquiry_type,full_name,work_email,phone,organization,service_id,project_summary,estimated_timeline,budget_range,consent,source_page,ip_hash,user_agent,duplicate_key)VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14)RETURNING id`, in.InquiryType, in.FullName, in.WorkEmail, null(in.Phone), null(in.Organization), in.ServiceID, in.ProjectSummary, null(in.EstimatedTimeline), null(in.BudgetRange), in.Consent, null(in.SourcePage), hash(s.hashSecret, ip), truncate(ua, 500), dup).Scan(&id)
	if e != nil {
		if strings.Contains(e.Error(), "inquiries_duplicate_idx") {
			return "", ErrDuplicate
		}
		return "", e
	}
	go s.notify(in, id)
	return id, nil
}
func (s *Service) notify(in Input, id string) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	for _, to := range s.recipients {
		if e := s.mail.Send(ctx, mailer.Message{To: to, Subject: "New Kadi Labs project inquiry", Text: fmt.Sprintf("Inquiry %s from %s (%s). Review it in the administration portal.", id, in.FullName, in.WorkEmail)}); e != nil {
			s.logger.Error("inquiry notification failed", "inquiry_id", id)
		}
	}
	if e := s.mail.Send(ctx, mailer.Message{To: in.WorkEmail, Subject: "We received your Kadi Labs inquiry", Text: "Thank you for contacting Kadi Labs. Our team has received your inquiry and will review it. Please do not send confidential credentials by email."}); e != nil {
		s.logger.Error("inquiry confirmation failed", "inquiry_id", id)
	}
}
func (s *Service) List(ctx context.Context, status, search string, limit, offset int) ([]json.RawMessage, error) {
	rows, e := s.db.Query(ctx, `SELECT to_jsonb(i)-'ip_hash'-'duplicate_key' FROM inquiries i WHERE archived_at IS NULL AND ($1='' OR status::text=$1)AND($2='' OR full_name ILIKE '%'||$2||'%' OR work_email ILIKE '%'||$2||'%' OR organization ILIKE '%'||$2||'%')ORDER BY created_at DESC LIMIT $3 OFFSET $4`, status, search, limit, offset)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []json.RawMessage{}
	for rows.Next() {
		var b []byte
		if e = rows.Scan(&b); e != nil {
			return nil, e
		}
		out = append(out, b)
	}
	return out, rows.Err()
}
func (s *Service) Get(ctx context.Context, id string) (json.RawMessage, error) {
	var b []byte
	e := s.db.QueryRow(ctx, `SELECT to_jsonb(i)-'ip_hash'-'duplicate_key' FROM inquiries i WHERE id=$1`, id).Scan(&b)
	return b, e
}
func (s *Service) Update(ctx context.Context, id, status, assigned, notes string, archive bool) error {
	tag, e := s.db.Exec(ctx, `UPDATE inquiries SET status=COALESCE(NULLIF($2,''),status),assigned_to=CASE WHEN $3='' THEN assigned_to ELSE $3::uuid END,internal_notes=CASE WHEN $4='' THEN internal_notes ELSE $4 END,archived_at=CASE WHEN $5 THEN now()ELSE archived_at END,updated_at=now()WHERE id=$1`, id, status, assigned, notes, archive)
	if e == nil && tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return e
}
func (s *Service) Export(ctx context.Context) ([][]string, error) {
	rows, e := s.db.Query(ctx, `SELECT id::text,inquiry_type,full_name,work_email,COALESCE(organization,''),status::text,created_at::text FROM inquiries WHERE archived_at IS NULL ORDER BY created_at DESC LIMIT 10000`)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := [][]string{{"id", "type", "name", "email", "organization", "status", "created_at"}}
	for rows.Next() {
		r := make([]string, 7)
		p := make([]any, 7)
		for i := range r {
			p[i] = &r[i]
		}
		if e = rows.Scan(p...); e != nil {
			return nil, e
		}
		out = append(out, r)
	}
	return out, rows.Err()
}
func (s *Service) CleanupRetention(ctx context.Context) (int64, error) {
	tag, err := s.db.Exec(ctx, `DELETE FROM inquiries WHERE created_at < now()-(COALESCE((SELECT (value#>>'{}')::int FROM site_settings WHERE key='inquiry_retention_days'),730)*interval '1 day')`)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}
func hash(secret, v string) string {
	h := sha256.Sum256([]byte(secret + "|" + v))
	return hex.EncodeToString(h[:])
}
func null(v string) any {
	if v == "" {
		return nil
	}
	return v
}
func truncate(v string, n int) string {
	if len(v) > n {
		return v[:n]
	}
	return v
}
