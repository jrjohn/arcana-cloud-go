package security_test

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/jrjohn/arcana-cloud-go/internal/config"
	"github.com/jrjohn/arcana-cloud-go/internal/domain/entity"
	"github.com/jrjohn/arcana-cloud-go/internal/security"
	"github.com/jrjohn/arcana-cloud-go/internal/testutil/mocks"
)

var errStore = errors.New("store is gone")

// sessionStore counts the questions; its answer can change at any time.
type sessionStore struct {
	active bool
	err    error
	asked  int
}

func (s *sessionStore) verifier(t *testing.T) (*security.AccessTokenVerifier, func(userID uint, sessionID string) string) {
	t.Helper()
	provider := security.NewJWTProvider(&config.JWTConfig{Secret: "verifier-test-value", AccessTokenDuration: time.Hour, Issuer: "test"})
	store := mocks.SessionStoreFunc(func(context.Context, string) (bool, error) {
		s.asked++
		return s.active, s.err
	})
	return security.NewAccessTokenVerifier(provider, store), func(userID uint, sessionID string) string {
		token, err := provider.GenerateAccessToken(&entity.User{ID: userID, Username: "u"}, sessionID)
		if err != nil {
			t.Fatal(err)
		}
		return token
	}
}

func want(t *testing.T, v *security.AccessTokenVerifier, token string, wanted error) {
	t.Helper()
	claims, err := v.Verify(t.Context(), token)
	if !errors.Is(err, wanted) {
		t.Fatalf("Verify() error = %v, want %v", err, wanted)
	}
	if (claims == nil) != (wanted != nil) {
		t.Fatalf("Verify() claims = %v with error %v", claims, err)
	}
}

func TestAccessTokenVerifier_SessionEndedElsewhere_RefusedAfterFiveSeconds(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		store := &sessionStore{active: true}
		v, token := store.verifier(t)
		tok := token(1, "s")
		want(t, v, tok, nil)

		store.active = false // ended by another server process
		time.Sleep(5*time.Second - time.Millisecond)
		want(t, v, tok, nil)
		if store.asked != 1 {
			t.Errorf("store asked %d times within five seconds, want 1", store.asked)
		}
		time.Sleep(time.Millisecond)
		want(t, v, tok, security.ErrInvalidToken)
	})
}

func TestAccessTokenVerifier_UseDoesNotProlongTheCache(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		store := &sessionStore{active: true}
		v, token := store.verifier(t)
		tok := token(1, "s")
		want(t, v, tok, nil)
		store.active = false
		for range 4 {
			time.Sleep(time.Second)
			want(t, v, tok, nil)
		}
		time.Sleep(time.Second)
		want(t, v, tok, security.ErrInvalidToken)
	})
}

func TestAccessTokenVerifier_ForgottenSessionsAreCheckedAtOnce(t *testing.T) {
	for name, forget := range map[string]func(v *security.AccessTokenVerifier){
		"session": func(v *security.AccessTokenVerifier) { v.ForgetSession("mine") },
		"user":    func(v *security.AccessTokenVerifier) { v.ForgetUser(1) },
	} {
		t.Run(name, func(t *testing.T) {
			store := &sessionStore{active: true}
			v, token := store.verifier(t)
			mine, other := token(1, "mine"), token(2, "other")
			want(t, v, mine, nil)
			want(t, v, other, nil)

			store.active = false
			forget(v)
			want(t, v, mine, security.ErrInvalidToken)
			want(t, v, other, nil) // still remembered
		})
	}
}

func TestAccessTokenVerifier_StoreError_RefusesAndAsksAgain(t *testing.T) {
	store := &sessionStore{err: errStore}
	v, token := store.verifier(t)
	tok := token(1, "s")
	want(t, v, tok, security.ErrSessionUnknown)
	want(t, v, tok, errStore)
	store.active, store.err = true, nil
	want(t, v, tok, nil)
}

func TestAccessTokenVerifier_TokenWithoutSession_RefusedWithoutAsking(t *testing.T) {
	store := &sessionStore{active: true}
	v, token := store.verifier(t)
	want(t, v, token(1, ""), security.ErrInvalidToken)
	want(t, v, "not-a-token", security.ErrInvalidToken)
	if store.asked != 0 {
		t.Errorf("store asked %d times, want 0", store.asked)
	}
}
