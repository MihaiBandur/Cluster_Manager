package httpx

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

const problemContentType = "application/problem+json"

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

func AbortWithProblem(c *gin.Context, status int, detail string) {
	AbortWithFields(c, status, detail, nil)
}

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
