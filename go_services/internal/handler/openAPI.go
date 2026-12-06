package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

const openAPIPath = basePath + "/openapi.json"

func serveOpenAPI(document []byte) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Data(http.StatusOK, "application/json", document)
	}
}
