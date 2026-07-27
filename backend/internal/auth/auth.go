package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"net"
	"net/http"
	"strings"
	"time"

	"golang.org/x/crypto/argon2"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrAccountUnavailable = errors.New("account unavailable")
	ErrSessionInvalid     = errors.New("session invalid")
	ErrThrottled          = errors.New("authentication throttled")
	ErrDuplicateEmail     = errors.New("email already exists")
	ErrLastSuperAdmin     = errors.New("cannot remove final active super administrator")
)

type User struct {
	ID, FullName, Email, PasswordHash, Status string
	LastLoginAt                               *time.Time
	PasswordChangedAt, CreatedAt, UpdatedAt   time.Time
	Roles, Permissions                        []string
}
type Session struct {
	ID, UserID string
	CSRFHash   [32]byte
	ExpiresAt  time.Time
	User       User
}
type Audit struct {
	ActorID, Action, TargetType, TargetID, RequestID, IP, UserAgent, Outcome string
}
type Store interface {
	UserByEmail(context.Context, string) (User, error)
	UserByID(context.Context, string) (User, error)
	CreateUser(context.Context, string, string, string) (User, error)
	CreateSession(context.Context, string, []byte, []byte, time.Time, string, string) (Session, error)
	SessionByHash(context.Context, []byte) (Session, error)
	TouchSession(context.Context, string) error
	RevokeSession(context.Context, string) error
	RevokeAllSessions(context.Context, string) error
	RevokeOtherSessions(context.Context, string, string) error
	UpdateLastLogin(context.Context, string) error
	UpdatePassword(context.Context, string, string) error
	Authorization(context.Context, string) ([]string, []string, error)
	RecentFailures(context.Context, []byte, time.Duration) (int, error)
	RecordAttempt(context.Context, []byte, string, bool) error
	CreateReset(context.Context, string, []byte, time.Time) error
	ConsumeReset(context.Context, []byte) (string, error)
	Audit(context.Context, Audit) error
}

type Service struct {
	store         Store
	ttl, resetTTL time.Duration
	pepper        string
	now           func() time.Time
}

func NewService(store Store, ttl time.Duration, pepper string) *Service {
	return &Service{store: store, ttl: ttl, resetTTL: 30 * time.Minute, pepper: pepper, now: time.Now}
}

type LoginResult struct {
	User        User
	Token, CSRF string
	ExpiresAt   time.Time
}

func (s *Service) Login(ctx context.Context, email, password, ip, agent string) (LoginResult, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	emailHash := s.hash([]byte(email))
	failures, _ := s.store.RecentFailures(ctx, emailHash[:], 15*time.Minute)
	if failures >= 8 {
		return LoginResult{}, ErrThrottled
	}
	user, err := s.store.UserByEmail(ctx, email)
	valid := err == nil && VerifyPassword(user.PasswordHash, password)
	_ = s.store.RecordAttempt(ctx, emailHash[:], ip, valid)
	if !valid {
		return LoginResult{}, ErrInvalidCredentials
	}
	if user.Status != "active" {
		return LoginResult{}, ErrInvalidCredentials
	}
	token, err := randomToken()
	if err != nil {
		return LoginResult{}, err
	}
	csrf, err := randomToken()
	if err != nil {
		return LoginResult{}, err
	}
	tokenHash, csrfHash := s.hash([]byte(token)), s.hash([]byte(csrf))
	expires := s.now().Add(s.ttl)
	session, err := s.store.CreateSession(ctx, user.ID, tokenHash[:], csrfHash[:], expires, ip, truncate(agent, 512))
	if err != nil {
		return LoginResult{}, err
	}
	_ = s.store.UpdateLastLogin(ctx, user.ID)
	user.Roles, user.Permissions, _ = s.store.Authorization(ctx, user.ID)
	_ = s.store.Audit(ctx, Audit{ActorID: user.ID, Action: "auth.login", TargetType: "user", TargetID: user.ID, IP: ip, UserAgent: truncate(agent, 512), Outcome: "success"})
	return LoginResult{User: user, Token: token, CSRF: csrf, ExpiresAt: session.ExpiresAt}, nil
}
func (s *Service) Authenticate(ctx context.Context, token string) (Session, error) {
	if token == "" {
		return Session{}, ErrSessionInvalid
	}
	hash := s.hash([]byte(token))
	session, err := s.store.SessionByHash(ctx, hash[:])
	if err != nil || session.ExpiresAt.Before(s.now()) || session.User.Status != "active" {
		return Session{}, ErrSessionInvalid
	}
	session.User.Roles, session.User.Permissions, _ = s.store.Authorization(ctx, session.User.ID)
	_ = s.store.TouchSession(ctx, session.ID)
	return session, nil
}
func (s *Service) ValidateCSRF(session Session, token string) bool {
	hash := s.hash([]byte(token))
	return subtle.ConstantTimeCompare(session.CSRFHash[:], hash[:]) == 1
}
func (s *Service) Logout(ctx context.Context, sessionID string) error {
	return s.store.RevokeSession(ctx, sessionID)
}
func (s *Service) LogoutAll(ctx context.Context, userID string) error {
	err := s.store.RevokeAllSessions(ctx, userID)
	if err == nil {
		_ = s.store.Audit(ctx, Audit{ActorID: userID, Action: "auth.logout_all", TargetType: "user", TargetID: userID, Outcome: "success"})
	}
	return err
}
func (s *Service) ChangePassword(ctx context.Context, session Session, current, next string) error {
	user, err := s.store.UserByID(ctx, session.UserID)
	if err != nil || !VerifyPassword(user.PasswordHash, current) {
		return ErrInvalidCredentials
	}
	hash, err := HashPassword(next)
	if err != nil {
		return err
	}
	if err = s.store.UpdatePassword(ctx, user.ID, hash); err != nil {
		return err
	}
	err = s.store.RevokeOtherSessions(ctx, user.ID, session.ID)
	if err == nil {
		_ = s.store.Audit(ctx, Audit{ActorID: user.ID, Action: "auth.password_changed", TargetType: "user", TargetID: user.ID, Outcome: "success"})
	}
	return err
}
func (s *Service) CreateReset(ctx context.Context, email string) (string, error) {
	user, err := s.store.UserByEmail(ctx, strings.ToLower(strings.TrimSpace(email)))
	if err != nil || user.Status != "active" {
		return "", nil
	}
	token, err := randomToken()
	if err != nil {
		return "", err
	}
	hash := s.hash([]byte(token))
	return token, s.store.CreateReset(ctx, user.ID, hash[:], s.now().Add(s.resetTTL))
}
func (s *Service) ResetPassword(ctx context.Context, token, password string) error {
	hash := s.hash([]byte(token))
	userID, err := s.store.ConsumeReset(ctx, hash[:])
	if err != nil {
		return ErrInvalidCredentials
	}
	passwordHash, err := HashPassword(password)
	if err != nil {
		return err
	}
	if err = s.store.UpdatePassword(ctx, userID, passwordHash); err != nil {
		return err
	}
	err = s.store.RevokeAllSessions(ctx, userID)
	if err == nil {
		_ = s.store.Audit(ctx, Audit{ActorID: userID, Action: "auth.password_reset", TargetType: "user", TargetID: userID, Outcome: "success"})
	}
	return err
}
func (s *Service) hash(value []byte) [32]byte {
	return sha256.Sum256(append([]byte(s.pepper), value...))
}

func HashPassword(password string) (string, error) {
	if len(password) < 12 || len(password) > 1024 {
		return "", errors.New("password must contain 12 to 1024 characters")
	}
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	hash := argon2.IDKey([]byte(password), salt, 3, 64*1024, 2, 32)
	return "argon2id$v=19$m=65536,t=3,p=2$" + base64.RawStdEncoding.EncodeToString(salt) + "$" + base64.RawStdEncoding.EncodeToString(hash), nil
}
func VerifyPassword(encoded, password string) bool {
	parts := strings.Split(encoded, "$")
	if len(parts) != 5 {
		return false
	}
	salt, e1 := base64.RawStdEncoding.DecodeString(parts[3])
	expected, e2 := base64.RawStdEncoding.DecodeString(parts[4])
	if e1 != nil || e2 != nil {
		return false
	}
	actual := argon2.IDKey([]byte(password), salt, 3, 64*1024, 2, 32)
	return subtle.ConstantTimeCompare(actual, expected) == 1
}
func randomToken() (string, error) {
	b := make([]byte, 32)
	_, err := rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b), err
}
func ClientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil {
		return host
	}
	return r.RemoteAddr
}
func truncate(v string, n int) string {
	if len(v) > n {
		return v[:n]
	}
	return v
}
