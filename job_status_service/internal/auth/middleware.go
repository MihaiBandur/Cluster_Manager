package auth

import (
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"job-status-service/internal/httpx"
)

const identityKey = "auth.identity"

func Middleware(validator TokenValidator) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, ok := bearerToken(c.GetHeader("Authorization"))
		if !ok {
			c.Header("WWW-Authenticate", "Bearer")
			httpx.AbortWithProblem(c, http.StatusUnauthorized, "Lipseste header-ul Authorization.")
			return
		}

		identity, err := validator.Validate(c.Request.Context(), token)
		switch {
		case err == nil:
			c.Set(identityKey, identity)
			c.Set(httpx.UserKey, identity.Role.String()+" "+identity.UID)
		case errors.Is(err, ErrInvalidToken):
			c.Header("WWW-Authenticate", `Bearer error="invalid_token"`)
			httpx.AbortWithProblem(c, http.StatusUnauthorized, "Token-ul este invalid")
		case errors.Is(err, ErrUnavailable):
			log.Printf("autentificare: %v", err)
			httpx.AbortWithProblem(c, http.StatusServiceUnavailable, "Serviciul de autentificare nu este disponibil momentan.")
		default:
			log.Printf("autentificare: %v", err)
			httpx.AbortWithProblem(c, http.StatusInternalServerError, "Eroare interna a serverului.")
		}
	}
}

func RequireMaintainer() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !FromContext(c).IsMaintainer() {
			httpx.AbortWithProblem(c, http.StatusForbidden, "Operatia este permisa doar maintainerilor.")
			return
		}
		c.Next()
	}
}
func FromContext(c *gin.Context) Identity {
	value, _ := c.Get(identityKey)
	identity, _ := value.(Identity)
	return identity
}

func bearerToken(header string) (string, bool) {
	scheme, token, found := strings.Cut(header, " ")
	if !found || !strings.EqualFold(scheme, "Bearer") {
		return "", false
	}
	token = strings.TrimSpace(token)
	return token, token != ""
}
