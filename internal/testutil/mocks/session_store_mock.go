package mocks

import "context"

// SessionStoreFunc answers whether a session is active (security.SessionStore).
type SessionStoreFunc func(ctx context.Context, sessionID string) (bool, error)

// IsSessionActive calls the function.
func (f SessionStoreFunc) IsSessionActive(ctx context.Context, sessionID string) (bool, error) {
	return f(ctx, sessionID)
}

// EverySessionActive is a store in which no session was ended.
var EverySessionActive = SessionStoreFunc(func(context.Context, string) (bool, error) { return true, nil })
