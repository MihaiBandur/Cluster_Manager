package jobstatus

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"job-management-service/internal/auth"
)

// fakeClock: un ceas pe care testul il muta inainte, in loc sa astepte un minut real.
type fakeClock struct {
	t time.Time
}

func (f *fakeClock) now() time.Time {
	return f.t
}

func TestSessionStore(t *testing.T) {
	clock := &fakeClock{t: time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)}
	store := newSessionStore(time.Minute, clock.now)
	ana := auth.Identity{UID: anaUID, Role: auth.RoleMaintainer}

	token, expires := store.create(ana)
	if want := clock.t.Add(time.Minute); !expires.Equal(want) {
		t.Errorf("expires = %v, vrem %v", expires, want)
	}
	if identity, ok := store.take(token); !ok || identity != ana {
		t.Fatalf("take = %v, %v; vrem identitatea anei", identity, ok)
	}
	if _, ok := store.take(token); ok {
		t.Error("al doilea take a reusit; un token trebuie sa mearga o singura data")
	}
	if _, ok := store.take("token-inexistent"); ok {
		t.Error("take a reusit pentru un token inexistent")
	}

	// Expirare: dupa exact un minut token-ul nu mai e valid.
	late, _ := store.create(ana)
	clock.t = clock.t.Add(time.Minute)
	if _, ok := store.take(late); ok {
		t.Error("take a reusit dupa expirare")
	}

	// Curatenie: un token expirat si nefolosit e sters la urmatorul create.
	store.create(ana)
	clock.t = clock.t.Add(time.Minute)
	store.create(ana)
	if n := len(store.sessions); n != 1 {
		t.Errorf("au ramas %d sesiuni, vrem 1 (doar cea noua)", n)
	}
}

// Cereri simultane pe acelasi store. Ruleaza cu go test -race: fara mutex, detectorul de
// curse raporteaza accesul concurent la map.
func TestSessionStoreConcurrent(t *testing.T) {
	store := newSessionStore(time.Minute, time.Now)
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() {
			token, _ := store.create(auth.Identity{UID: anaUID, Role: auth.RoleMaintainer})
			if _, ok := store.take(token); !ok {
				t.Error("take a esuat pentru un token proaspat")
			}
		})
	}
	wg.Wait()
}

func post(router *gin.Engine, path, token string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, path, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestCreateSession(t *testing.T) {
	router := newTestRouter()
	before := time.Now()
	rec := post(router, sessionsPath, adminToken)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, vrem 201 (%s)", rec.Code, rec.Body)
	}

	var body struct {
		Token     string    `json:"token"`
		ExpiresAt time.Time `json:"expires_at"`
		Links     map[string]struct {
			Href string `json:"href"`
		} `json:"_links"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	location := rec.Header().Get("Location")
	if location != sessionsPath+"/"+body.Token || body.Links["self"].Href != location {
		t.Errorf("Location = %q, self = %q, token = %q", location, body.Links["self"].Href, body.Token)
	}
	if len(body.Token) != 26 || strings.Trim(body.Token, "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567") != "" {
		t.Errorf("token = %q, vrem 26 de caractere base32", body.Token)
	}
	if body.ExpiresAt.Before(before.Add(sessionTTL)) {
		t.Errorf("expires_at = %v, vrem cel putin %v", body.ExpiresAt, before.Add(sessionTTL))
	}

	// Doua cereri primesc token-uri diferite.
	second := post(router, sessionsPath, adminToken)
	if second.Header().Get("Location") == location {
		t.Error("doua sesiuni au acelasi token")
	}

	// L4 2.2, punctul 5: si ruta de sesiune cere token.
	if rec := post(router, sessionsPath, ""); rec.Code != http.StatusUnauthorized {
		t.Errorf("fara token: status = %d, vrem 401", rec.Code)
	}
}
