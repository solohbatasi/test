package media

import (
	"bytes"
	"context"
	"errors"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/kadilabs/kadi-labs/backend/internal/storage"
)

const MaxBytes int64 = 10 << 20

var types = map[string]string{"image/jpeg": ".jpg", "image/png": ".png", "application/pdf": ".pdf", "application/vnd.openxmlformats-officedocument.wordprocessingml.document": ".docx"}

type Service struct {
	db      *pgxpool.Pool
	store   storage.Store
	scanner storage.Scanner
	driver  string
}

func New(db *pgxpool.Pool, st storage.Store, sc storage.Scanner, driver string) *Service {
	return &Service{db, st, sc, driver}
}
func (s *Service) Upload(ctx context.Context, file *multipart.FileHeader, alt, caption, attribution, visibility, actor string) (string, error) {
	if file == nil || file.Size > MaxBytes {
		return "", errors.New("invalid size")
	}
	if visibility != "public" && visibility != "private" {
		return "", errors.New("invalid visibility")
	}
	f, e := file.Open()
	if e != nil {
		return "", e
	}
	defer f.Close()
	data, e := io.ReadAll(io.LimitReader(f, MaxBytes+1))
	if e != nil || int64(len(data)) > MaxBytes {
		return "", errors.New("invalid size")
	}
	mime := http.DetectContentType(data)
	ext, ok := types[mime]
	if !ok {
		return "", errors.New("invalid MIME type")
	}
	if strings.HasPrefix(mime, "image/") && strings.TrimSpace(alt) == "" {
		return "", errors.New("alt text is required")
	}
	if e = s.scanner.Scan(ctx, bytes.NewReader(data)); e != nil {
		return "", errors.New("file rejected")
	}
	prefix := "public"
	if visibility == "private" {
		prefix = "private"
	}
	key, e := storage.RandomKey(prefix+"/media", ext)
	if e != nil {
		return "", e
	}
	if e = s.store.Put(ctx, key, bytes.NewReader(data)); e != nil {
		return "", e
	}
	var width, height *int
	if strings.HasPrefix(mime, "image/") {
		if cfg, _, x := image.DecodeConfig(bytes.NewReader(data)); x == nil {
			width = &cfg.Width
			height = &cfg.Height
		}
	}
	var id string
	e = s.db.QueryRow(ctx, `INSERT INTO media_assets(storage_key,original_filename,mime_type,byte_size,width,height,alt_text,caption,attribution,uploaded_by,visibility,storage_driver,storage_path,malware_scan_status)VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$1,'clean')RETURNING id`, key, filepath.Base(file.Filename), mime, len(data), width, height, alt, caption, attribution, actor, visibility, s.driver).Scan(&id)
	if e != nil {
		_ = s.store.Delete(ctx, key)
	}
	return id, e
}
func (s *Service) OpenPublic(ctx context.Context, id string) (io.ReadCloser, string, error) {
	var key, mime string
	e := s.db.QueryRow(ctx, `SELECT storage_key,mime_type FROM media_assets WHERE id=$1 AND visibility='public'`, id).Scan(&key, &mime)
	if e != nil {
		return nil, "", e
	}
	r, e := s.store.Open(ctx, key)
	return r, mime, e
}
func (s *Service) Delete(ctx context.Context, id string, detach bool) error {
	tx, e := s.db.Begin(ctx)
	if e != nil {
		return e
	}
	defer tx.Rollback(ctx)
	var key string
	var uses int
	e = tx.QueryRow(ctx, `SELECT m.storage_key,(SELECT count(*)FROM media_attachments WHERE media_id=m.id)+(SELECT count(*)FROM products WHERE cover_media_id=m.id)+(SELECT count(*)FROM services WHERE cover_media_id=m.id)+(SELECT count(*)FROM industries WHERE cover_media_id=m.id)+(SELECT count(*)FROM case_studies WHERE cover_media_id=m.id)FROM media_assets m WHERE id=$1 FOR UPDATE`, id).Scan(&key, &uses)
	if e != nil {
		return e
	}
	if uses > 0 && !detach {
		return errors.New("media is actively referenced")
	}
	if detach {
		_, e = tx.Exec(ctx, `DELETE FROM media_attachments WHERE media_id=$1;UPDATE products SET cover_media_id=NULL WHERE cover_media_id=$1;UPDATE services SET cover_media_id=NULL WHERE cover_media_id=$1;UPDATE industries SET cover_media_id=NULL WHERE cover_media_id=$1;UPDATE case_studies SET cover_media_id=NULL WHERE cover_media_id=$1`, id)
		if e != nil {
			return e
		}
	}
	if _, e = tx.Exec(ctx, `DELETE FROM media_assets WHERE id=$1`, id); e != nil {
		return e
	}
	if e = tx.Commit(ctx); e != nil {
		return e
	}
	return s.store.Delete(ctx, key)
}
