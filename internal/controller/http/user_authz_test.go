package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jrjohn/arcana-cloud-go/internal/domain/entity"
	"github.com/jrjohn/arcana-cloud-go/internal/dto/response"
	"github.com/jrjohn/arcana-cloud-go/internal/testutil/mocks"
)

// IDOR regression: a normal user must not read another user's record by id or
// by username; the owner and an admin may. Exercised through RegisterRoutes
// with real JWTs so the middleware chain is the production one.
func TestUserController_UserScopedReads_Authz(t *testing.T) {
	alice := &entity.User{Username: "alice", Email: "a@x.test", Role: entity.RoleUser}
	alice.ID = 1
	bob := &entity.User{Username: "bob", Email: "b@x.test", Role: entity.RoleUser}
	bob.ID = 2
	admin := &entity.User{Username: "root", Email: "r@x.test", Role: entity.RoleAdmin}
	admin.ID = 3

	userService := mocks.NewMockUserService()
	userService.GetByIDFunc = func(_ context.Context, id uint) (*response.UserResponse, error) {
		return &response.UserResponse{ID: id, Username: "alice"}, nil
	}
	userService.GetByUsernameFunc = func(_ context.Context, u string) (*response.UserResponse, error) {
		return &response.UserResponse{ID: 1, Username: u}, nil
	}
	securityService, jwtProvider := setupSecurityService(t)
	authMiddleware := setupAuthMiddleware(t, jwtProvider, securityService)
	controller := newUserControllerForTest(userService, securityService, authMiddleware)

	router := setupTestRouter()
	controller.RegisterRoutes(router.Group("/api/v1"))

	token := func(u *entity.User) string {
		tok, err := jwtProvider.GenerateAccessToken(u, "session")
		if err != nil {
			t.Fatal(err)
		}
		return tok
	}

	cases := []struct {
		name   string
		path   string
		caller *entity.User
		want   int
	}{
		{"owner reads own id", "/api/v1/users/1", alice, http.StatusOK},
		{"other user reads id", "/api/v1/users/1", bob, http.StatusForbidden},
		{"admin reads id", "/api/v1/users/1", admin, http.StatusOK},
		{"owner reads own username", "/api/v1/users/username/alice", alice, http.StatusOK},
		{"other user reads username", "/api/v1/users/username/alice", bob, http.StatusForbidden},
		{"other user probes unknown username", "/api/v1/users/username/nobody", bob, http.StatusForbidden},
		{"admin reads username", "/api/v1/users/username/alice", admin, http.StatusOK},
		{"anonymous reads id", "/api/v1/users/1", nil, http.StatusUnauthorized},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			if tc.caller != nil {
				req.Header.Set("Authorization", "Bearer "+token(tc.caller))
			}
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)
			if w.Code != tc.want {
				t.Errorf("%s: status = %d, want %d (body %s)", tc.path, w.Code, tc.want, w.Body.String())
			}
		})
	}
}
