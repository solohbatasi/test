package settings

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5/pgxpool"
	"reflect"
	"strings"
)

type Service struct{ db *pgxpool.Pool }

func New(db *pgxpool.Pool) *Service { return &Service{db: db} }
func (s *Service) Public(ctx context.Context) (map[string]json.RawMessage, error) {
	rows, e := s.db.Query(ctx, `SELECT key,value FROM site_settings WHERE is_public=true AND is_secret=false AND(key NOT LIKE 'microsoft_partner_%' OR EXISTS(SELECT 1 FROM site_settings v WHERE v.key='microsoft_partner_verified' AND v.value='true'::jsonb))`)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := map[string]json.RawMessage{}
	for rows.Next() {
		var k string
		var v []byte
		if e = rows.Scan(&k, &v); e != nil {
			return nil, e
		}
		out[k] = v
	}
	return out, rows.Err()
}
func (s *Service) All(ctx context.Context) (map[string]json.RawMessage, error) {
	rows, e := s.db.Query(ctx, `SELECT key,CASE WHEN is_secret THEN '"[redacted]"'::jsonb ELSE value END FROM site_settings`)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := map[string]json.RawMessage{}
	for rows.Next() {
		var k string
		var v []byte
		if e = rows.Scan(&k, &v); e != nil {
			return nil, e
		}
		out[k] = v
	}
	return out, rows.Err()
}
func (s *Service) Set(ctx context.Context, key string, value json.RawMessage, actor string) error {
	if !json.Valid(value) {
		return errors.New("invalid JSON")
	}
	var valueType string
	if err := s.db.QueryRow(ctx, `SELECT value_type FROM site_settings WHERE key=$1`, key).Scan(&valueType); err != nil {
		return errors.New("unknown setting")
	}
	var decoded any
	if err := json.Unmarshal(value, &decoded); err != nil {
		return errors.New("invalid value")
	}
	validType := valueType == "json" ||
		valueType == "string" && decoded != nil && reflect.TypeOf(decoded).Kind() == reflect.String ||
		valueType == "boolean" && decoded != nil && reflect.TypeOf(decoded).Kind() == reflect.Bool ||
		valueType == "number" && decoded != nil && reflect.TypeOf(decoded).Kind() == reflect.Float64
	if !validType {
		return errors.New("setting value has the wrong type")
	}
	if strings.HasPrefix(key, "microsoft_partner_") {
		var verified bool
		if key == "microsoft_partner_verified" && json.Unmarshal(value, &verified) == nil && verified {
			var badge, url string
			if e := s.db.QueryRow(ctx, `SELECT COALESCE((SELECT value#>>'{}' FROM site_settings WHERE key='microsoft_partner_badge'),''),COALESCE((SELECT value#>>'{}' FROM site_settings WHERE key='microsoft_partner_url'),'')`).Scan(&badge, &url); e != nil || badge == "" || !strings.HasPrefix(url, "https://") {
				return errors.New("approved badge and HTTPS URL are required")
			}
		}
	}
	tag, e := s.db.Exec(ctx, `UPDATE site_settings SET value=$2,updated_by=$3,updated_at=now()WHERE key=$1`, key, value, actor)
	if e == nil && tag.RowsAffected() == 0 {
		return errors.New("unknown setting")
	}
	return e
}
