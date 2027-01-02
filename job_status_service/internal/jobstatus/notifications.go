package jobstatus

import (
	"net/http"
	"slices"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"

	"job-status-service/internal/httpx"
	"job-status-service/internal/repository"
)

const (
	writeWait = 10 * time.Second
	pongWait  = 60 * time.Second

	pingPeriod = pongWait * 9 / 10

	maxMessageSize = 512
)

type notificationHandler struct {
	store    *sessionStore
	hub      *hub
	users    repository.UserRepository
	upgrader websocket.Upgrader
}

func newNotificationHandler(store *sessionStore, h *hub, users repository.UserRepository, allowedOrigins []string) *notificationHandler {
	return &notificationHandler{
		store: store,
		hub:   h,
		users: users,
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				origin := r.Header.Get("Origin")
				return origin == "" || slices.Contains(allowedOrigins, origin)
			},
		},
	}
}

// @Summary Deschide conexiunea WebSocket pentru notificari
// @Description Cererea este un handshake WebSocket (RFC 6455). Dupa 101, serverul trimite cate un mesaj JSON
// @Description la fiecare schimbare de stare a unui task, cu id, state, status si link-ul self.
// @Param token path string true "Token-ul primit la crearea sesiunii"
// @Produce application/problem+json
// @Failure 403 {object} httpx.Problem "Originea cererii nu este permisa"
// @Failure 404 {object} httpx.Problem "Sesiunea nu exista, a expirat sau a fost deja folosita"
// @Failure 426 {object} httpx.Problem "Cererea nu este un handshake WebSocket"
// @Header 426 {string} Upgrade "websocket"
// @Failure default {object} httpx.Problem "Eroare interna (500) sau serviciu indisponibil (503)"
// @Produce plain
// @Failure 400 {string} string "Sec-WebSocket-Key sau Sec-WebSocket-Version lipseste ori nu este valid"
// @Success 101 "Conexiunea WebSocket este deschisa"
// @Router /api/status/sessions/{token} [get]
func (h *notificationHandler) connect(c *gin.Context) {
	if !websocket.IsWebSocketUpgrade(c.Request) {
		c.Header("Upgrade", "websocket")
		c.Header("Connection", "Upgrade")
		httpx.AbortWithProblem(c, http.StatusUpgradeRequired,
			"Resursa se deschide doar ca WebSocket (GET cu Upgrade: websocket).")
		return
	}

	if !h.upgrader.CheckOrigin(c.Request) {
		httpx.AbortWithProblem(c, http.StatusForbidden, "Originea cererii nu este permisa.")
		return
	}

	identity, ok := h.store.take(c.Param("token"))
	if !ok {
		httpx.AbortWithProblem(c, http.StatusNotFound, "Sesiunea de notificare nu exista sau a expirat.")
		return
	}

	c.Set(httpx.UserKey, identity.Role.String()+" "+identity.UID)

	owner, restricted, err := resolveOwner(c.Request.Context(), h.users, identity)
	if err != nil {
		abortError(c, err)
		return
	}

	cl := newClient(owner, restricted)
	h.hub.add(cl)
	c.Status(http.StatusSwitchingProtocols)
	conn, err := h.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		h.hub.remove(cl)
		return
	}

	go writePump(conn, cl.send)
	go h.readPump(conn, cl)

}

func (h *notificationHandler) readPump(conn *websocket.Conn, cl *client) {
	defer h.hub.remove(cl) // inchide cl.send, deci si writePump se opreste
	conn.SetReadLimit(maxMessageSize)
	conn.SetReadDeadline(time.Now().Add(pongWait))
	conn.SetPongHandler(func(string) error {
		return conn.SetReadDeadline(time.Now().Add(pongWait))
	})
	for {
		if _, _, err := conn.ReadMessage(); err != nil {
			return
		}

	}
}

func writePump(conn *websocket.Conn, send <-chan []byte) {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		conn.Close()
	}()
	for {
		select {
		case msg, ok := <-send:
			conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				// Hub-ul a inchis canalul. Daca a fost din cauza cozii pline, clientul afla
				// de ce si poate reface lista cu GET /tasks inainte de o sesiune noua.
				conn.WriteMessage(websocket.CloseMessage,
					websocket.FormatCloseMessage(websocket.CloseTryAgainLater, "prea multe notificari netrimise"))
				return
			}
			if err := conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				return
			}
		case <-ticker.C:
			conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
