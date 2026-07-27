package auth

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PGStore struct{ pool *pgxpool.Pool }

func NewPGStore(pool *pgxpool.Pool) *PGStore { return &PGStore{pool: pool} }

const userCols = `id::text, full_name, email::text, password_hash, status, last_login_at, password_changed_at, created_at, updated_at`

func scanUser(row pgx.Row) (User, error) {
	var u User
	err := row.Scan(&u.ID, &u.FullName, &u.Email, &u.PasswordHash, &u.Status, &u.LastLoginAt, &u.PasswordChangedAt, &u.CreatedAt, &u.UpdatedAt)
	return u, err
}
func (s *PGStore) UserByEmail(ctx context.Context, email string) (User, error) {
	return scanUser(s.pool.QueryRow(ctx, `SELECT `+userCols+` FROM users WHERE email=$1 LIMIT 1`, email))
}
func (s *PGStore) UserByID(ctx context.Context, id string) (User, error) {
	return scanUser(s.pool.QueryRow(ctx, `SELECT `+userCols+` FROM users WHERE id=$1 LIMIT 1`, id))
}
func (s *PGStore) CreateUser(ctx context.Context, name, email, hash string) (User, error) {
	return scanUser(s.pool.QueryRow(ctx, `INSERT INTO users(full_name,email,password_hash) VALUES($1,$2,$3) RETURNING `+userCols, name, email, hash))
}
func (s *PGStore) CreateSession(ctx context.Context, userID string, token, csrf []byte, expires time.Time, ip, agent string) (Session, error) {
	var v Session
	v.UserID = userID
	v.ExpiresAt = expires
	err := s.pool.QueryRow(ctx, `INSERT INTO sessions(user_id,token_hash,csrf_token_hash,expires_at,ip_address,user_agent) VALUES($1,$2,$3,$4,NULLIF($5,'')::inet,$6) RETURNING id::text`, userID, token, csrf, expires, ip, agent).Scan(&v.ID)
	copy(v.CSRFHash[:], csrf)
	return v, err
}
func (s *PGStore) SessionByHash(ctx context.Context, hash []byte) (Session, error) {
	var v Session
	var csrf []byte
	err := s.pool.QueryRow(ctx, `SELECT s.id::text,s.user_id::text,s.csrf_token_hash,s.expires_at,u.id::text,u.full_name,u.email::text,u.password_hash,u.status,u.last_login_at,u.password_changed_at,u.created_at,u.updated_at FROM sessions s JOIN users u ON u.id=s.user_id WHERE s.token_hash=$1 AND s.revoked_at IS NULL AND s.expires_at>now() LIMIT 1`, hash).
		Scan(&v.ID, &v.UserID, &csrf, &v.ExpiresAt, &v.User.ID, &v.User.FullName, &v.User.Email, &v.User.PasswordHash, &v.User.Status, &v.User.LastLoginAt, &v.User.PasswordChangedAt, &v.User.CreatedAt, &v.User.UpdatedAt)
	copy(v.CSRFHash[:], csrf)
	return v, err
}
func (s *PGStore) TouchSession(ctx context.Context, id string) error {
	_, e := s.pool.Exec(ctx, `UPDATE sessions SET last_used_at=now() WHERE id=$1 AND last_used_at<now()-interval '5 minutes'`, id)
	return e
}
func (s *PGStore) RevokeSession(ctx context.Context, id string) error {
	_, e := s.pool.Exec(ctx, `UPDATE sessions SET revoked_at=now() WHERE id=$1 AND revoked_at IS NULL`, id)
	return e
}
func (s *PGStore) RevokeAllSessions(ctx context.Context, id string) error {
	_, e := s.pool.Exec(ctx, `UPDATE sessions SET revoked_at=now() WHERE user_id=$1 AND revoked_at IS NULL`, id)
	return e
}
func (s *PGStore) RevokeOtherSessions(ctx context.Context, u, id string) error {
	_, e := s.pool.Exec(ctx, `UPDATE sessions SET revoked_at=now() WHERE user_id=$1 AND id<>$2 AND revoked_at IS NULL`, u, id)
	return e
}
func (s *PGStore) UpdateLastLogin(ctx context.Context, id string) error {
	_, e := s.pool.Exec(ctx, `UPDATE users SET last_login_at=now(),updated_at=now() WHERE id=$1`, id)
	return e
}
func (s *PGStore) UpdatePassword(ctx context.Context, id, hash string) error {
	_, e := s.pool.Exec(ctx, `UPDATE users SET password_hash=$2,password_changed_at=now(),updated_at=now() WHERE id=$1`, id, hash)
	return e
}
func (s *PGStore) Authorization(ctx context.Context, id string) ([]string, []string, error) {
	rows, e := s.pool.Query(ctx, `SELECT DISTINCT r.key,COALESCE(p.key,'') FROM user_roles ur JOIN roles r ON r.id=ur.role_id LEFT JOIN role_permissions rp ON rp.role_id=r.id LEFT JOIN permissions p ON p.id=rp.permission_id WHERE ur.user_id=$1 ORDER BY r.key,COALESCE(p.key,'')`, id)
	if e != nil {
		return nil, nil, e
	}
	defer rows.Close()
	rm, pm := map[string]bool{}, map[string]bool{}
	for rows.Next() {
		var r, p string
		if e = rows.Scan(&r, &p); e != nil {
			return nil, nil, e
		}
		rm[r] = true
		if p != "" {
			pm[p] = true
		}
	}
	roles, perms := make([]string, 0, len(rm)), make([]string, 0, len(pm))
	for x := range rm {
		roles = append(roles, x)
	}
	for x := range pm {
		perms = append(perms, x)
	}
	return roles, perms, rows.Err()
}
func (s *PGStore) RecentFailures(ctx context.Context, h []byte, w time.Duration) (int, error) {
	var n int
	e := s.pool.QueryRow(ctx, `SELECT count(*) FROM authentication_attempts WHERE email_hash=$1 AND successful=false AND attempted_at>now()-$2::interval`, h, w.String()).Scan(&n)
	return n, e
}
func (s *PGStore) RecordAttempt(ctx context.Context, h []byte, ip string, ok bool) error {
	_, e := s.pool.Exec(ctx, `INSERT INTO authentication_attempts(email_hash,ip_address,successful) VALUES($1,NULLIF($2,'')::inet,$3)`, h, ip, ok)
	return e
}
func (s *PGStore) CreateReset(ctx context.Context, id string, h []byte, e time.Time) error {
	_, x := s.pool.Exec(ctx, `INSERT INTO password_reset_tokens(user_id,token_hash,expires_at) VALUES($1,$2,$3)`, id, h, e)
	return x
}
func (s *PGStore) ConsumeReset(ctx context.Context, h []byte) (string, error) {
	var id string
	e := s.pool.QueryRow(ctx, `UPDATE password_reset_tokens SET used_at=now() WHERE token_hash=$1 AND used_at IS NULL AND expires_at>now() RETURNING user_id::text`, h).Scan(&id)
	return id, e
}
func (s *PGStore) Audit(ctx context.Context, a Audit) error {
	m, _ := json.Marshal(map[string]any{})
	_, e := s.pool.Exec(ctx, `INSERT INTO audit_logs(actor_user_id,action,target_type,target_id,request_id,ip_address,user_agent,outcome,metadata) VALUES(NULLIF($1,'')::uuid,$2,$3,NULLIF($4,'')::uuid,$5,NULLIF($6,'')::inet,$7,$8,$9)`, a.ActorID, a.Action, a.TargetType, a.TargetID, a.RequestID, a.IP, a.UserAgent, a.Outcome, m)
	return e
}
func (s *PGStore) CleanupExpiredSessions(ctx context.Context) (int64, error) {
	tag, err := s.pool.Exec(ctx, `DELETE FROM sessions WHERE expires_at<now()-interval '7 days' OR revoked_at<now()-interval '30 days'`)
	return tag.RowsAffected(), err
}

var _ Store = (*PGStore)(nil)
var _ = errors.Is
