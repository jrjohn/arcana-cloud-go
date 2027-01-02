package security

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"sync"
	"time"
)

// SessionCacheDuration is how long another server process may go on accepting the access
// tokens of a session that was ended here.
const SessionCacheDuration = 5 * time.Second

// sessionCacheLimit is the number of remembered sessions at which the outdated ones are removed.
const sessionCacheLimit = 10_000

// ErrSessionUnknown means that it could not be looked up whether the session still exists.
// The token must be refused.
var ErrSessionUnknown = errors.New("session could not be checked")

// SessionStore knows which sessions were not ended yet.
type SessionStore interface {
	// IsSessionActive reports whether the session exists, was not ended and has not expired.
	IsSessionActive(ctx context.Context, sessionID string) (bool, error)
}

type knownSession struct {
	userID uint
	until  time.Time
}

// AccessTokenVerifier decides whether a request with an access token is let in: the token must
// be genuine and not expired, and its session must still be active.
type AccessTokenVerifier struct {
	jwtProvider *JWTProvider
	sessions    SessionStore
	now         func() time.Time

	mu    sync.Mutex
	known map[string]knownSession // active sessions only
}

// NewAccessTokenVerifier creates a new AccessTokenVerifier instance
func NewAccessTokenVerifier(jwtProvider *JWTProvider, sessions SessionStore) *AccessTokenVerifier {
	return &AccessTokenVerifier{
		jwtProvider: jwtProvider,
		sessions:    sessions,
		now:         time.Now,
		known:       make(map[string]knownSession),
	}
}

// Verify returns the claims of an access token that may be used now. The error is
// ErrExpiredToken, ErrInvalidToken (also for an ended session) or ErrSessionUnknown.
func (v *AccessTokenVerifier) Verify(ctx context.Context, tokenString string) (*UserClaims, error) {
	claims, err := v.jwtProvider.ValidateAccessToken(tokenString)
	if err != nil {
		return nil, err
	}
	if claims.SessionID == "" { // a refresh token, or issued before sessions were stored
		return nil, ErrInvalidToken
	}
	if v.isKnown(claims.SessionID) {
		return claims, nil
	}

	asked := v.now() // the answer is as old as the question
	active, err := v.sessions.IsSessionActive(ctx, claims.SessionID)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrSessionUnknown, err)
	}
	if !active {
		return nil, ErrInvalidToken
	}
	v.remember(claims, asked.Add(SessionCacheDuration))
	return claims, nil
}

// ForgetSession makes the next request of the session ask the store again.
func (v *AccessTokenVerifier) ForgetSession(sessionID string) {
	v.mu.Lock()
	defer v.mu.Unlock()
	delete(v.known, sessionID)
}

// ForgetUser makes the next request of each session of the user ask the store again.
func (v *AccessTokenVerifier) ForgetUser(userID uint) {
	v.mu.Lock()
	defer v.mu.Unlock()
	maps.DeleteFunc(v.known, func(_ string, s knownSession) bool { return s.userID == userID })
}

func (v *AccessTokenVerifier) isKnown(sessionID string) bool {
	v.mu.Lock()
	defer v.mu.Unlock()
	session, ok := v.known[sessionID]
	return ok && v.now().Before(session.until)
}

func (v *AccessTokenVerifier) remember(claims *UserClaims, until time.Time) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if len(v.known) >= sessionCacheLimit {
		now := v.now()
		maps.DeleteFunc(v.known, func(_ string, s knownSession) bool { return !now.Before(s.until) })
		if len(v.known) >= sessionCacheLimit { // all in use: this one asks again next time
			return
		}
	}
	v.known[claims.SessionID] = knownSession{userID: claims.UserID, until: until}
}
