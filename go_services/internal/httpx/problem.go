// in fisierul asta se defineste cum dam un raspuns http in care avem o eroare
package httpx

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

const problemContentType = "application/problem+json"

// defenim un struct in care vrem sa punem informatiil necesare unei cereri http care are un raspuns gresit
type Problem struct {
	Type     string       `json:"type"`
	Title    string       `json:"title"`
	Status   int          `json:"status"`
	Detail   string       `json:"detail,omitempty" validate:"optional"`
	Instance string       `json:"instance,omitempty" validate:"optional"`
	Errors   []FieldError `json:"errors,omitempty" validate:"optional"`
}

type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// ne facem o funtie care pune doar codul de eorare si cauza
func AbortWithProblem(c *gin.Context, status int, detail string) {
	AbortWithFields(c, status, detail, nil)
}

// o functie care pune totul intr-un raspuns negativ de la server
func AbortWithFields(c *gin.Context, status int, detail string, fields []FieldError) {
	reason := detail
	for _, field := range fields {
		reason += " [" + field.Field + ": " + field.Message + "]"
	}
	c.Set(reasonKey, reason)

	c.Header("Content-Type", problemContentType)
	c.AbortWithStatusJSON(status, Problem{
		Type:     "about:blank",
		Title:    http.StatusText(status),
		Status:   status,
		Detail:   detail,
		Instance: c.Request.URL.Path,
		Errors:   fields,
	})
}
