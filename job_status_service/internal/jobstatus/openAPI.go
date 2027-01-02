package jobstatus

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Informatiile generale ale documentului OpenAPI. Rutele sunt descrise de etichetele de
// deasupra fiecarui handler; din toate, swag genereaza api/openapi.yaml.
//
// @title Job Status Service
// @version 1.0.0
// @description Arata starea task-urilor si trimite notificari cand aceasta se schimba.
// @securityDefinitions.bearerauth bearerAuth
// @bearerFormat JWS

const openAPIPath = basePath + "/openapi.json"

// @Summary Documentul OpenAPI al serviciului
// @Produce json
// @Success 200 {object} object "Documentul, in format JSON"
// @Router /api/status/openapi.json [get]
func serveOpenAPI(document []byte) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Data(http.StatusOK, "application/json", document)
	}
}
