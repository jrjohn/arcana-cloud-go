package http

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestRespondError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	known := errors.New("known")
	reply := errorReply{known, http.StatusConflict, "already there"}

	for name, tc := range map[string]struct {
		err    error
		status int
		body   string
	}{
		"known":   {known, http.StatusConflict, "already there"},
		"wrapped": {fmt.Errorf("saving: %w", known), http.StatusConflict, "already there"},
		"unknown": {errors.New("dial db.internal"), http.StatusInternalServerError, "it failed"},
	} {
		rec := httptest.NewRecorder()
		ctx, _ := gin.CreateTestContext(rec)
		respondError(ctx, tc.err, "it failed", reply)
		if rec.Code != tc.status || !strings.Contains(rec.Body.String(), tc.body) {
			t.Errorf("%s: %d %s", name, rec.Code, rec.Body)
		}
		if strings.Contains(rec.Body.String(), "db.internal") {
			t.Errorf("%s: the cause reached the client", name)
		}
	}
}
