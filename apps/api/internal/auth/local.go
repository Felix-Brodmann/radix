package auth

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"sync"
	"time"
)

const (
	CookieName = "radix_session"
	LaunchTTL  = 120 * time.Second
)

type Principal struct {
	UserID string
}

type principalKey struct{}

func WithPrincipal(ctx context.Context, principal Principal) context.Context {
	return context.WithValue(ctx, principalKey{}, principal)
}

func PrincipalFromContext(ctx context.Context) (Principal, bool) {
	principal, ok := ctx.Value(principalKey{}).(Principal)
	return principal, ok
}

type LocalSession struct {
	sessionID string
	principal Principal
	now       func() time.Time

	mu        sync.Mutex
	launchID  string
	expiresAt time.Time
}

func NewLocalSession(userID string, now func() time.Time) *LocalSession {
	return &LocalSession{sessionID: randomID(), principal: Principal{UserID: userID}, now: now}
}

func randomID() string {
	var bytes [32]byte
	rand.Read(bytes[:])
	return base64.RawURLEncoding.EncodeToString(bytes[:])
}

// IssueLaunch replaces the outstanding invitation without disrupting established tabs.
func (s *LocalSession) IssueLaunch() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.launchID = randomID()
	s.expiresAt = s.now().Add(LaunchTTL)
	return s.launchID
}

func (s *LocalSession) RedeemLaunch(id string) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.launchID == "" || !s.now().Before(s.expiresAt) {
		s.launchID = ""
		return "", false
	}
	if subtle.ConstantTimeCompare([]byte(id), []byte(s.launchID)) != 1 {
		return "", false
	}
	s.launchID = ""
	return s.sessionID, true
}

func (s *LocalSession) Authenticate(id string) (Principal, bool) {
	if subtle.ConstantTimeCompare([]byte(id), []byte(s.sessionID)) != 1 {
		return Principal{}, false
	}
	return s.principal, s.principal.UserID != ""
}
