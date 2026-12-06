package jobstatus

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"job-management-service/internal/auth"
)

const adminToken = "token-admin"

// fakeValidator raspunde in locul serviciului gRPC (ca in testele JMS).
type fakeValidator map[string]auth.Identity

func (f fakeValidator) Validate(_ context.Context, token string) (auth.Identity, error) {
	if identity, ok := f[token]; ok {
		return identity, nil
	}
	return auth.Identity{}, auth.ErrInvalidToken
}

func newTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	gin.DefaultWriter = io.Discard
	return newRouter(Dependencies{
		Validator: fakeValidator{adminToken: {UID: "admin", Role: auth.RoleAdmin}},
	}, newHub())
}

func get(router *gin.Engine, path, token string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestRoot(t *testing.T) {
	rec := get(newTestRouter(), basePath, adminToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, vrem 200 (%s)", rec.Code, rec.Body)
	}
	var body struct {
		Links map[string]struct {
			Href string `json:"href"`
		} `json:"_links"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Links["self"].Href != basePath {
		t.Errorf("self = %q, vrem %q", body.Links["self"].Href, basePath)
	}
}

// L4 2.2, punctul 5: token absent sau invalid -> 401.
func TestRootRequiresToken(t *testing.T) {
	router := newTestRouter()
	for name, token := range map[string]string{"fara token": "", "token invalid": "gresit"} {
		if rec := get(router, basePath, token); rec.Code != http.StatusUnauthorized {
			t.Errorf("%s: status = %d, vrem 401", name, rec.Code)
		}
	}
}
