package jobstatus

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"go.mongodb.org/mongo-driver/v2/bson"

	"job-management-service/internal/auth"
	"job-management-service/internal/model"
	"job-management-service/internal/repository/mongodb"
	"job-management-service/internal/repository/mongodb/mongotest"
)

const allowedOrigin = "http://localhost:5173"

// newWSServer porneste un server HTTP adevarat: WebSocket-ul are nevoie de o conexiune TCP
// pe care s-o preia (Hijack), iar httptest.ResponseRecorder nu are asa ceva.
func newWSServer(t *testing.T, deps Dependencies) (*httptest.Server, *hub) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	gin.DefaultWriter = io.Discard
	if deps.Validator == nil {
		deps.Validator = fakeValidator{adminToken: {UID: "admin", Role: auth.RoleAdmin}}
	}
	deps.AllowedOrigins = []string{allowedOrigin}
	h := newHub()
	server := httptest.NewServer(newRouter(deps, h))
	t.Cleanup(server.Close)
	return server, h
}

// createSession face POST /sessions si intoarce Location (calea relativa a WebSocket-ului).
func createSession(t *testing.T, server *httptest.Server, token string) string {
	t.Helper()
	req, _ := http.NewRequest(http.MethodPost, server.URL+sessionsPath, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("POST %s: status = %d, vrem 201", sessionsPath, resp.StatusCode)
	}
	return resp.Header.Get("Location")
}

// dial deschide WebSocket-ul pe calea data; origin gol inseamna un client fara browser.
func dial(server *httptest.Server, path, origin string) (*websocket.Conn, *http.Response, error) {
	header := http.Header{}
	if origin != "" {
		header.Set("Origin", origin)
	}
	url := "ws" + strings.TrimPrefix(server.URL, "http") + path
	return websocket.DefaultDialer.Dial(url, header)
}

// expectRejected verifica un handshake respins inainte de 101, cu problem+json.
func expectRejected(t *testing.T, resp *http.Response, err error, want int) {
	t.Helper()
	if !errors.Is(err, websocket.ErrBadHandshake) || resp == nil {
		t.Fatalf("err = %v, vrem un handshake respins cu %d", err, want)
	}
	if resp.StatusCode != want {
		t.Errorf("status = %d, vrem %d", resp.StatusCode, want)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "application/problem+json" {
		t.Errorf("Content-Type = %q, vrem application/problem+json", ct)
	}
}

// waitFor asteapta pana cand cond devine adevarata (goroutinele conexiunii lucreaza in paralel).
func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timpul a expirat: %s", what)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func readText(t *testing.T, conn *websocket.Conn) string {
	t.Helper()
	conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	kind, msg, err := conn.ReadMessage()
	if err != nil {
		t.Fatalf("citirea notificarii: %v", err)
	}
	if kind != websocket.TextMessage {
		t.Fatalf("tip cadru = %d, vrem text", kind)
	}
	return string(msg)
}

// Un GET obisnuit (fara Upgrade) primeste 426 si afla ce protocol trebuie (RFC 9110, 15.5.22).
func TestConnectRequiresUpgrade(t *testing.T) {
	server, _ := newWSServer(t, Dependencies{})
	resp, err := http.Get(server.URL + createSession(t, server, adminToken))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusUpgradeRequired {
		t.Errorf("status = %d, vrem 426", resp.StatusCode)
	}
	if got := resp.Header.Get("Upgrade"); got != "websocket" {
		t.Errorf("Upgrade = %q, vrem websocket", got)
	}
}

func TestConnectUnknownSession(t *testing.T) {
	server, _ := newWSServer(t, Dependencies{})
	_, resp, err := dial(server, sessionsPath+"/NUEXISTA", "")
	expectRejected(t, resp, err, http.StatusNotFound)
}

// Token-ul se foloseste o singura data: a doua conexiune cu el primeste 404.
func TestConnectSingleUse(t *testing.T) {
	server, h := newWSServer(t, Dependencies{})
	location := createSession(t, server, adminToken)

	conn, resp, err := dial(server, location, "")
	if err != nil {
		t.Fatalf("prima conexiune: %v", err)
	}
	defer conn.Close()
	if resp.StatusCode != http.StatusSwitchingProtocols {
		t.Errorf("status = %d, vrem 101", resp.StatusCode)
	}
	if n := h.count(); n != 1 {
		t.Errorf("count = %d, vrem 1", n)
	}

	_, resp, err = dial(server, location, "")
	expectRejected(t, resp, err, http.StatusNotFound)
}

// O pagina de pe alta origine e respinsa cu 403 (RFC 6455, 4.2.2), fara sa consume token-ul.
func TestConnectOrigin(t *testing.T) {
	server, _ := newWSServer(t, Dependencies{})
	location := createSession(t, server, adminToken)

	_, resp, err := dial(server, location, "http://evil.example")
	expectRejected(t, resp, err, http.StatusForbidden)

	conn, _, err := dial(server, location, allowedOrigin)
	if err != nil {
		t.Fatalf("originea permisa, acelasi token: %v", err)
	}
	conn.Close()
}

// Cand clientul inchide conexiunea, readPump il scoate din hub.
func TestDisconnectRemovesClient(t *testing.T) {
	server, h := newWSServer(t, Dependencies{})
	conn, _, err := dial(server, createSession(t, server, adminToken), "")
	if err != nil {
		t.Fatal(err)
	}
	conn.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""))
	conn.Close()
	waitFor(t, "clientul inchis sa iasa din hub", func() bool { return h.count() == 0 })
}

// Ce trimite hub-ul ajunge pe conexiune, ca mesaj text.
func TestNotificationDeliveredToAdmin(t *testing.T) {
	server, h := newWSServer(t, Dependencies{})
	conn, _, err := dial(server, createSession(t, server, adminToken), "")
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	// Clientul e in hub inainte de 101, deci mesajul nu se pierde.
	if n := h.broadcast(bson.NewObjectID(), []byte(`{"id":"1"}`)); n != 1 {
		t.Fatalf("livrat la %d clienti, vrem 1", n)
	}
	if got := readText(t, conn); got != `{"id":"1"}` {
		t.Errorf("mesaj = %s", got)
	}
}

// Maintainerul primeste doar notificarile task-urilor proprii (L4 2.2, punctele 5 si 6).
func TestNotificationFilteredForMaintainer(t *testing.T) {
	db := mongotest.Require(t)
	users := mongodb.NewUserRepository(db)
	ana, err := users.Create(context.Background(), model.User{IDUserGRPC: anaUID, UserName: "ana"})
	if err != nil {
		t.Fatal(err)
	}
	server, h := newWSServer(t, Dependencies{
		Validator: fakeValidator{anaToken: {UID: anaUID, Role: auth.RoleMaintainer}},
		Users:     users,
	})
	conn, _, err := dial(server, createSession(t, server, anaToken), "")
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	h.broadcast(bson.NewObjectID(), []byte(`{"id":"altcineva"}`))
	h.broadcast(ana.ID, []byte(`{"id":"ana"}`))

	// Daca filtrul n-ar merge, primul mesaj citit ar fi cel strain.
	var got struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal([]byte(readText(t, conn)), &got); err != nil {
		t.Fatal(err)
	}
	if got.ID != "ana" {
		t.Errorf("primul mesaj e pentru %q, vrem ana", got.ID)
	}
}
