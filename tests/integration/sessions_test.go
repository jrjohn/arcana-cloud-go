//go:build integration

package integration

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/jrjohn/arcana-cloud-go/api/proto/pb"
	"github.com/jrjohn/arcana-cloud-go/internal/dto/response"
	grpcclient "github.com/jrjohn/arcana-cloud-go/internal/grpc/client"
	"github.com/jrjohn/arcana-cloud-go/internal/testutil"
)

// Sign in at the controller tier, sign out at the service tier: two servers, one database.
func TestIntegration_Layered_Logout_ReachesTheOtherServers(t *testing.T) {
	testutil.SkipIfShort(t)
	controller := getEnv("TEST_CONTROLLER_URL", "")
	serviceHost := getEnv("TEST_SERVICE_GRPC_HOST", "")
	if controller == "" || serviceHost == "" {
		t.Skip("TEST_CONTROLLER_URL or TEST_SERVICE_GRPC_HOST not set, skipping layered test")
	}

	client := &http.Client{Timeout: 30 * time.Second}
	call := func(method, path, token string, body any) (int, response.AuthResponse) {
		payload, err := json.Marshal(body)
		require.NoError(t, err)
		req, err := http.NewRequestWithContext(t.Context(), method, controller+path, bytes.NewReader(payload))
		require.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)
		resp, err := client.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()
		var reply struct {
			Data response.AuthResponse `json:"data"`
		}
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&reply))
		return resp.StatusCode, reply.Data
	}
	me := func(s response.AuthResponse) int {
		code, _ := call(http.MethodGet, "/api/v1/users/me", s.AccessToken, nil)
		return code
	}
	refresh := func(s response.AuthResponse) int {
		code, _ := call(http.MethodPost, "/api/v1/auth/refresh", "", map[string]string{"refresh_token": s.RefreshToken})
		return code
	}

	name, password := "session_"+uuid.NewString()[:8], "SecurePass123!"
	code, tablet := call(http.MethodPost, "/api/v1/auth/register", "", map[string]string{
		"username": name, "email": name + "@example.com", "password": password})
	require.Equal(t, http.StatusCreated, code)
	login := func() response.AuthResponse {
		code, tokens := call(http.MethodPost, "/api/v1/auth/login", "", map[string]string{"username_or_email": name, "password": password})
		require.Equal(t, http.StatusOK, code)
		return tokens
	}
	phone, laptop := login(), login()
	require.Equal(t, http.StatusOK, me(phone)) // the controller now remembers the session

	config := grpcclient.DefaultClientConfig(serviceHost, getEnvInt("TEST_SERVICE_GRPC_PORT", 9091))
	config.SharedSecret = os.Getenv("GRPC_SHARED_SECRET")
	service, err := grpcclient.NewGRPCClient(config, zap.NewNop())
	require.NoError(t, err)
	defer service.Close()
	_, err = service.AuthServiceClient().Logout(t.Context(), &pb.LogoutRequest{Token: phone.AccessToken})
	require.NoError(t, err)
	valid, err := service.AuthServiceClient().ValidateToken(t.Context(), &pb.ValidateTokenRequest{Token: phone.AccessToken})
	require.NoError(t, err)
	assert.False(t, valid.Valid)

	assert.Equal(t, http.StatusUnauthorized, refresh(phone))
	assert.Eventually(t, func() bool { return me(phone) == http.StatusUnauthorized }, 6*time.Second, 200*time.Millisecond)

	code, _ = call(http.MethodPost, "/api/v1/auth/logout", tablet.AccessToken, nil)
	assert.Equal(t, http.StatusOK, code)
	assert.Equal(t, http.StatusUnauthorized, me(tablet), "at once on the same server")
	assert.Equal(t, http.StatusUnauthorized, refresh(tablet))

	assert.Equal(t, http.StatusOK, me(laptop), "another device")
	assert.Equal(t, http.StatusOK, refresh(laptop))
}
