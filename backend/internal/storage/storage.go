package storage

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type Store interface {
	Put(context.Context, string, io.Reader) error
	Open(context.Context, string) (io.ReadCloser, error)
	Delete(context.Context, string) error
}
type Local struct{ root string }

func NewLocal(root string) (*Local, error) {
	a, e := filepath.Abs(root)
	if e != nil {
		return nil, e
	}
	if e = os.MkdirAll(a, 0700); e != nil {
		return nil, e
	}
	return &Local{root: a}, nil
}
func (l *Local) path(key string) (string, error) {
	p := filepath.Join(l.root, filepath.FromSlash(key))
	r, e := filepath.Abs(p)
	if e != nil || !strings.HasPrefix(r, l.root+string(os.PathSeparator)) {
		return "", errors.New("invalid storage key")
	}
	return r, nil
}
func (l *Local) Put(ctx context.Context, key string, r io.Reader) error {
	p, e := l.path(key)
	if e != nil {
		return e
	}
	if e = os.MkdirAll(filepath.Dir(p), 0700); e != nil {
		return e
	}
	f, e := os.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	defer f.Close()
	_, e = io.Copy(f, &contextReader{ctx, r})
	return e
}
func (l *Local) Open(_ context.Context, key string) (io.ReadCloser, error) {
	p, e := l.path(key)
	if e != nil {
		return nil, e
	}
	return os.Open(p)
}
func (l *Local) Delete(_ context.Context, key string) error {
	p, e := l.path(key)
	if e != nil {
		return e
	}
	return os.Remove(p)
}
func RandomKey(prefix, ext string) (string, error) {
	b := make([]byte, 24)
	if _, e := rand.Read(b); e != nil {
		return "", e
	}
	return prefix + "/" + hex.EncodeToString(b) + ext, nil
}

type contextReader struct {
	ctx context.Context
	r   io.Reader
}

func (c *contextReader) Read(p []byte) (int, error) {
	select {
	case <-c.ctx.Done():
		return 0, c.ctx.Err()
	default:
		return c.r.Read(p)
	}
}

type Scanner interface {
	Scan(context.Context, io.Reader) error
}
type NoopScanner struct{}

func (NoopScanner) Scan(context.Context, io.Reader) error { return nil }
