package jobstatus

import (
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"job-management-service/internal/httpx"
	"job-management-service/internal/repository"
)

// abortError traduce erorile din repository in raspunsuri HTTP (ca abortError din JMS).
func abortError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, repository.ErrNotFound):
		httpx.AbortWithProblem(c, http.StatusNotFound, "Task-ul cerut nu exista.")
	case errors.Is(err, repository.ErrUnavailable):
		log.Printf("baza de date: %v", err)
		httpx.AbortWithProblem(c, http.StatusServiceUnavailable, "Baza de date nu este disponibila momentan.")
	default:
		log.Printf("eroare interna: %v", err)
		httpx.AbortWithProblem(c, http.StatusInternalServerError, "Eroare interna a serverului.")
	}
}
