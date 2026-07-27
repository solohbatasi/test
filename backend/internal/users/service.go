package users

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	authdomain "github.com/kadilabs/kadi-labs/backend/internal/auth"
)

type Service struct{ pool *pgxpool.Pool }

func NewService(pool *pgxpool.Pool) *Service { return &Service{pool: pool} }
func (s *Service) List(ctx context.Context, limit, offset int) ([]authdomain.User, error) {
	rows, e := s.pool.Query(ctx, `SELECT u.id::text,u.full_name,u.email::text,u.status,u.last_login_at,u.password_changed_at,u.created_at,u.updated_at,COALESCE(array_agg(DISTINCT r.key) FILTER(WHERE r.key IS NOT NULL),'{}')::text[] FROM users u LEFT JOIN user_roles ur ON ur.user_id=u.id LEFT JOIN roles r ON r.id=ur.role_id GROUP BY u.id ORDER BY u.created_at DESC,u.id LIMIT $1 OFFSET $2`, limit, offset)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []authdomain.User{}
	for rows.Next() {
		var u authdomain.User
		if e = rows.Scan(&u.ID, &u.FullName, &u.Email, &u.Status, &u.LastLoginAt, &u.PasswordChangedAt, &u.CreatedAt, &u.UpdatedAt, &u.Roles); e != nil {
			return nil, e
		}
		out = append(out, u)
	}
	return out, rows.Err()
}
func (s *Service) Create(ctx context.Context, name, email, password string, roles []string, actor string) (authdomain.User, error) {
	hash, e := authdomain.HashPassword(password)
	if e != nil {
		return authdomain.User{}, e
	}
	tx, e := s.pool.Begin(ctx)
	if e != nil {
		return authdomain.User{}, e
	}
	defer tx.Rollback(ctx)
	var u authdomain.User
	e = tx.QueryRow(ctx, `INSERT INTO users(full_name,email,password_hash) VALUES($1,$2,$3) RETURNING id::text,full_name,email::text,status,created_at,updated_at`, strings.TrimSpace(name), strings.ToLower(strings.TrimSpace(email)), hash).Scan(&u.ID, &u.FullName, &u.Email, &u.Status, &u.CreatedAt, &u.UpdatedAt)
	if e != nil {
		return u, e
	}
	for _, role := range roles {
		tag, e := tx.Exec(ctx, `INSERT INTO user_roles(user_id,role_id,assigned_by) SELECT $1,id,$3 FROM roles WHERE key=$2 ON CONFLICT DO NOTHING`, u.ID, role, actor)
		if e != nil || tag.RowsAffected() != 1 {
			if e == nil {
				e = errors.New("invalid role")
			}
			return u, e
		}
	}
	return u, tx.Commit(ctx)
}
func (s *Service) SetStatus(ctx context.Context, id, status, actor string) error {
	tx, e := s.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.Serializable})
	if e != nil {
		return e
	}
	defer tx.Rollback(ctx)
	if status != "active" {
		var count int
		e = tx.QueryRow(ctx, `SELECT count(DISTINCT u.id) FROM users u JOIN user_roles ur ON ur.user_id=u.id JOIN roles r ON r.id=ur.role_id WHERE r.key='super_administrator' AND u.status='active'`).Scan(&count)
		if e != nil {
			return e
		}
		var isSuper bool
		e = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM user_roles ur JOIN roles r ON r.id=ur.role_id WHERE ur.user_id=$1 AND r.key='super_administrator')`, id).Scan(&isSuper)
		if e != nil {
			return e
		}
		if e = protectLastSuperAdministrator(count, isSuper); e != nil {
			return e
		}
	}
	_, e = tx.Exec(ctx, `UPDATE users SET status=$2,updated_at=now() WHERE id=$1`, id, status)
	if e != nil {
		return e
	}
	_, e = tx.Exec(ctx, `UPDATE sessions SET revoked_at=now() WHERE user_id=$1 AND $2<>'active' AND revoked_at IS NULL`, id, status)
	if e != nil {
		return e
	}
	return tx.Commit(ctx)
}
func (s *Service) AssignRole(ctx context.Context, id, role, actor string) error {
	tag, e := s.pool.Exec(ctx, `INSERT INTO user_roles(user_id,role_id,assigned_by) SELECT $1,id,$3 FROM roles WHERE key=$2 ON CONFLICT DO NOTHING`, id, role, actor)
	if e == nil && tag.RowsAffected() == 0 {
		return errors.New("invalid role")
	}
	return e
}
func (s *Service) Update(ctx context.Context, id, name, email string) error {
	tag, e := s.pool.Exec(ctx, `UPDATE users SET full_name=$2,email=$3,updated_at=now() WHERE id=$1`, id, strings.TrimSpace(name), strings.ToLower(strings.TrimSpace(email)))
	if e == nil && tag.RowsAffected() != 1 {
		return errors.New("user not found")
	}
	return e
}
func (s *Service) RemoveRole(ctx context.Context, id, role string) error {
	tx, e := s.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.Serializable})
	if e != nil {
		return e
	}
	defer tx.Rollback(ctx)
	if role == "super_administrator" {
		var count int
		e = tx.QueryRow(ctx, `SELECT count(DISTINCT u.id) FROM users u JOIN user_roles ur ON ur.user_id=u.id JOIN roles r ON r.id=ur.role_id WHERE r.key='super_administrator' AND u.status='active'`).Scan(&count)
		if e != nil {
			return e
		}
		var active bool
		e = tx.QueryRow(ctx, `SELECT status='active' FROM users WHERE id=$1`, id).Scan(&active)
		if e != nil {
			return e
		}
		if e = protectLastSuperAdministrator(count, active); e != nil {
			return e
		}
	}
	_, e = tx.Exec(ctx, `DELETE FROM user_roles WHERE user_id=$1 AND role_id=(SELECT id FROM roles WHERE key=$2)`, id, role)
	if e != nil {
		return e
	}
	return tx.Commit(ctx)
}
func (s *Service) RevokeSessions(ctx context.Context, id string) error {
	_, e := s.pool.Exec(ctx, `UPDATE sessions SET revoked_at=now() WHERE user_id=$1 AND revoked_at IS NULL`, id)
	return e
}

func protectLastSuperAdministrator(activeCount int, targetHasActiveAccess bool) error {
	if targetHasActiveAccess && activeCount <= 1 {
		return authdomain.ErrLastSuperAdmin
	}
	return nil
}
