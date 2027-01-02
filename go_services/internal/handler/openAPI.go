package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Informatiile generale ale documentului OpenAPI. Rutele sunt descrise de etichetele de
// deasupra fiecarui handler
//
// @title Job Management Service
// @version 1.0.0
// @description Gestioneaza calculatoarele, clusterele, scripturile si maintainerii asignati lor
// @securityDefinitions.bearerauth bearerAuth
// @bearerFormat JWS

const openAPIPath = basePath + "/openapi.json"

// @Summary Documentul OpenAPI al serviciului
// @Produce json
// @Success 200 {object} object "Documentul, in format JSON"
// @Router /api/manager/openapi.json [get]
func serveOpenAPI(document []byte) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Data(http.StatusOK, "application/json", document)
	}
}
