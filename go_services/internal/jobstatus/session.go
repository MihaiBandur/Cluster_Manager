package jobstatus

import (
	"crypto/rand"
	"net/http"
	"sync"
	"time"

	"job-management-service/internal/auth"
	"job-management-service/internal/httpx"

	"github.com/gin-gonic/gin"
)

const (
	sessionsPath = basePath + "/sessions"

	sessionTTL = time.Minute
)

type session struct {
	identity auth.Identity
	expires  time.Time
}

type sessionStore struct {
	mu       sync.Mutex
	sessions map[string]session
	ttl      time.Duration
	now      func() time.Time
}

func newSessionStore(ttl time.Duration, now func() time.Time) *sessionStore {
	return &sessionStore{
		sessions: map[string]session{},
		ttl:      ttl,
		now:      now,
	}
}

func (s *sessionStore) create(identity auth.Identity) (token string, expires time.Time) {
	token = rand.Text()

	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()

	for old, sess := range s.sessions {
		if !now.Before(sess.expires) {
			delete(s.sessions, old)
		}
	}

	expires = now.Add(s.ttl)
	s.sessions[token] = session{identity: identity, expires: expires}
	return token, expires
}

func (s *sessionStore) take(token string) (identity auth.Identity, ok bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sess, found := s.sessions[token]
	delete(s.sessions, token)
	if !found || !s.now().Before(sess.expires) {
		return auth.Identity{}, false
	}
	return sess.identity, true
}

type Session struct {
	Token     string      `json:"token"`
	ExpiresAt time.Time   `json:"expires_at"`
	Links     httpx.Links `json:"_links"`
}

type sessionHandler struct {
	store *sessionStore
}

func (h *sessionHandler) create(c *gin.Context) {
	token, expires := h.store.create(auth.FromContext(c))
	href := sessionsPath + "/" + token
	c.Header("Location", href)
	c.JSON(http.StatusCreated, Session{
		Token:     token,
		ExpiresAt: expires,
		Links:     httpx.Links{"self": {Href: href}},
	})
}
