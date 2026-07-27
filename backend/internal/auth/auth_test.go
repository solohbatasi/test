package auth

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

type memoryStore struct {
	mu                              sync.Mutex
	user                            User
	sessions                        map[string]Session
	resetHash                       []byte
	failures                        int
	revokeAll, revokeOther, revoked bool
}

func newMemoryStore(t *testing.T, status string) *memoryStore {
	t.Helper()
	h, e := HashPassword("Correct-password-123")
	if e != nil {
		t.Fatal(e)
	}
	return &memoryStore{user: User{ID: "00000000-0000-4000-8000-000000000001", FullName: "Admin User", Email: "admin@example.com", PasswordHash: h, Status: status}, sessions: map[string]Session{}}
}
func (*memoryStore) CreateUser(context.Context, string, string, string) (User, error) {
	return User{}, nil
}
func (m *memoryStore) UserByEmail(_ context.Context, e string) (User, error) {
	if e != m.user.Email {
		return User{}, errors.New("not found")
	}
	return m.user, nil
}
func (m *memoryStore) UserByID(context.Context, string) (User, error) { return m.user, nil }
func (m *memoryStore) CreateSession(_ context.Context, u string, token, csrf []byte, expires time.Time, _, _ string) (Session, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	s := Session{ID: "session", UserID: u, ExpiresAt: expires, User: m.user}
	copy(s.CSRFHash[:], csrf)
	m.sessions[string(token)] = s
	return s, nil
}
func (m *memoryStore) SessionByHash(_ context.Context, h []byte) (Session, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	s, ok := m.sessions[string(h)]
	if !ok || m.revoked {
		return Session{}, errors.New("not found")
	}
	return s, nil
}
func (*memoryStore) TouchSession(context.Context, string) error    { return nil }
func (m *memoryStore) RevokeSession(context.Context, string) error { m.revoked = true; return nil }
func (m *memoryStore) RevokeAllSessions(context.Context, string) error {
	m.revokeAll = true
	m.revoked = true
	return nil
}
func (m *memoryStore) RevokeOtherSessions(context.Context, string, string) error {
	m.revokeOther = true
	return nil
}
func (*memoryStore) UpdateLastLogin(context.Context, string) error { return nil }
func (m *memoryStore) UpdatePassword(_ context.Context, _ string, h string) error {
	m.user.PasswordHash = h
	return nil
}
func (*memoryStore) Authorization(context.Context, string) ([]string, []string, error) {
	return []string{"super_administrator"}, []string{"users.view"}, nil
}
func (m *memoryStore) RecentFailures(context.Context, []byte, time.Duration) (int, error) {
	return m.failures, nil
}
func (*memoryStore) RecordAttempt(context.Context, []byte, string, bool) error { return nil }
func (m *memoryStore) CreateReset(_ context.Context, _ string, h []byte, _ time.Time) error {
	m.resetHash = append([]byte(nil), h...)
	return nil
}
func (m *memoryStore) ConsumeReset(_ context.Context, h []byte) (string, error) {
	if string(h) != string(m.resetHash) || m.resetHash == nil {
		return "", errors.New("invalid")
	}
	m.resetHash = nil
	return m.user.ID, nil
}
func (*memoryStore) Audit(context.Context, Audit) error { return nil }

func TestLoginSuccessInvalidAndSuspended(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		store := newMemoryStore(t, "active")
		s := NewService(store, time.Hour, "pepper")
		result, e := s.Login(context.Background(), store.user.Email, "Correct-password-123", "127.0.0.1", "test")
		if e != nil || result.Token == "" || result.CSRF == "" {
			t.Fatalf("result=%+v err=%v", result, e)
		}
		if len(result.User.Permissions) != 1 {
			t.Fatal("authorization missing")
		}
	})
	t.Run("invalid", func(t *testing.T) {
		store := newMemoryStore(t, "active")
		_, e := NewService(store, time.Hour, "pepper").Login(context.Background(), store.user.Email, "wrong", "", "")
		if !errors.Is(e, ErrInvalidCredentials) {
			t.Fatalf("error=%v", e)
		}
	})
	t.Run("suspended is generic", func(t *testing.T) {
		store := newMemoryStore(t, "suspended")
		_, e := NewService(store, time.Hour, "pepper").Login(context.Background(), store.user.Email, "Correct-password-123", "", "")
		if !errors.Is(e, ErrInvalidCredentials) {
			t.Fatalf("error=%v", e)
		}
	})
}
func TestSessionExpirationAndRevocation(t *testing.T) {
	store := newMemoryStore(t, "active")
	s := NewService(store, time.Hour, "pepper")
	now := time.Now()
	s.now = func() time.Time { return now }
	r, _ := s.Login(context.Background(), store.user.Email, "Correct-password-123", "", "")
	if _, e := s.Authenticate(context.Background(), r.Token); e != nil {
		t.Fatal(e)
	}
	s.now = func() time.Time { return now.Add(2 * time.Hour) }
	if _, e := s.Authenticate(context.Background(), r.Token); !errors.Is(e, ErrSessionInvalid) {
		t.Fatalf("error=%v", e)
	}
	_ = s.Logout(context.Background(), "session")
	if !store.revoked {
		t.Fatal("session not revoked")
	}
	_ = s.LogoutAll(context.Background(), store.user.ID)
	if !store.revokeAll {
		t.Fatal("all sessions not revoked")
	}
}
func TestCSRFPasswordResetAndChange(t *testing.T) {
	store := newMemoryStore(t, "active")
	s := NewService(store, time.Hour, "pepper")
	r, _ := s.Login(context.Background(), store.user.Email, "Correct-password-123", "", "")
	session, _ := s.Authenticate(context.Background(), r.Token)
	if !s.ValidateCSRF(session, r.CSRF) || s.ValidateCSRF(session, "wrong") {
		t.Fatal("CSRF comparison failed")
	}
	token, e := s.CreateReset(context.Background(), store.user.Email)
	if e != nil || token == "" {
		t.Fatal(e)
	}
	if e = s.ResetPassword(context.Background(), token, "New-password-456"); e != nil || !store.revokeAll {
		t.Fatalf("reset err=%v", e)
	}
	store.revoked = false
	store.revokeAll = false
	if e = s.ChangePassword(context.Background(), session, "New-password-456", "Another-password-789"); e != nil || !store.revokeOther {
		t.Fatalf("change err=%v", e)
	}
	if e = s.ResetPassword(context.Background(), token, "Reuse-password-000"); !errors.Is(e, ErrInvalidCredentials) {
		t.Fatal("reset token was reusable")
	}
}
