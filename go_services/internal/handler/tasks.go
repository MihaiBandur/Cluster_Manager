package handler

import (
	"context"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"

	"job-management-service/internal/auth"
	"job-management-service/internal/dto"
	"job-management-service/internal/httpx"
	"job-management-service/internal/model"
	"job-management-service/internal/service"
)

const statusTasksPath = "/api/status/tasks"

func statusTasksHref(statusURL string) string {
	return strings.TrimSuffix(statusURL, "/") + statusTasksPath
}

// taskHandler este controller-ul pentru rularea scripturilor
type taskHandler struct {
	svc       *service.Service
	statusURL string
}

// taskLinks: task-ul, colectia, scriptul si tinta (calculatorul sau clusterul).
func taskLinks(task model.Task, status string) httpx.Links {
	collection := statusTasksHref(status)
	links := httpx.Links{
		"self":   {Href: collection + "/" + task.ID.Hex()},
		"parent": {Href: collection},
		"script": {Href: scriptsPath + "/" + task.IDScript.Hex()},
	}
	if task.Target.Tip == model.TipCluster {
		links["cluster"] = httpx.Link{Href: clustersPath + "/" + task.Target.ID.Hex()}
	} else {
		links["computer"] = httpx.Link{Href: computersPath + "/" + task.Target.ID.Hex()}
	}
	return links
}

// launchOnComputer: POST /computers/:id/scripts/:scriptId/tasks.
// Raspunsul e 202 Accepted  cererea a fost acceptata, dar rularea abia
// incepe. Location si self duc la task, care e "monitorul de stare" cerut de RFC.
//
// @Summary Ruleaza un script pe un calculator
// @Security bearerAuth[maintainer]
// @Param id path string true "Id-ul calculatorului (ObjectID, 24 de caractere hexazecimale)" minlength(24) maxlength(24)
// @Param scriptId path string true "Id-ul scriptului (ObjectID, 24 de caractere hexazecimale)" minlength(24) maxlength(24)
// @Produce application/problem+json
// @Failure 400 {object} httpx.Problem "Un id din adresa nu este valid"
// @Failure 401 {object} httpx.Problem "Token-ul lipseste sau nu este valid"
// @Header 401 {string} WWW-Authenticate "Bearer"
// @Failure 403 {object} httpx.Problem "Doar maintainerul caruia ii este repartizat calculatorul are acces"
// @Failure 404 {object} httpx.Problem "Calculatorul sau scriptul nu exista"
// @Failure 409 {object} httpx.Problem "Scriptul nu este activ sau nu este instalat pe calculator"
// @Failure default {object} httpx.Problem "Eroare interna (500) sau serviciu indisponibil (503)"
// @Produce json
// @Success 202 {object} dto.Task "Cererea a fost acceptata; task-ul arata starea rularii"
// @Header 202 {string} Location "Adresa task-ului, in Job Status Service"
// @Router /api/manager/computers/{id}/scripts/{scriptId}/tasks [post]
func (h *taskHandler) launchOnComputer(c *gin.Context) {
	h.launch(c, h.svc.LaunchOnComputer)
}

// launchOnCluster: POST /clusters/:id/scripts/:scriptId/tasks
//
// @Summary Ruleaza un script pe toate calculatoarele unui cluster
// @Security bearerAuth[maintainer]
// @Param id path string true "Id-ul clusterului (ObjectID, 24 de caractere hexazecimale)" minlength(24) maxlength(24)
// @Param scriptId path string true "Id-ul scriptului (ObjectID, 24 de caractere hexazecimale)" minlength(24) maxlength(24)
// @Produce application/problem+json
// @Failure 400 {object} httpx.Problem "Un id din adresa nu este valid"
// @Failure 401 {object} httpx.Problem "Token-ul lipseste sau nu este valid"
// @Header 401 {string} WWW-Authenticate "Bearer"
// @Failure 403 {object} httpx.Problem "Doar maintainerul caruia ii este repartizat clusterul are acces"
// @Failure 404 {object} httpx.Problem "Clusterul sau scriptul nu exista"
// @Failure 409 {object} httpx.Problem "Scriptul nu este activ, nu este instalat pe toate calculatoarele sau clusterul este gol"
// @Failure default {object} httpx.Problem "Eroare interna (500) sau serviciu indisponibil (503)"
// @Produce json
// @Success 202 {object} dto.Task "Cererea a fost acceptata; task-ul arata starea rularii"
// @Header 202 {string} Location "Adresa task-ului, in Job Status Service"
// @Router /api/manager/clusters/{id}/scripts/{scriptId}/tasks [post]
func (h *taskHandler) launchOnCluster(c *gin.Context) {
	h.launch(c, h.svc.LaunchOnCluster)
}

type launchFunc func(ctx context.Context, identity auth.Identity, targetID, scriptID bson.ObjectID) (model.Task, error)

// functie care ne ajuta sa lansam in executie un task
func (h *taskHandler) launch(c *gin.Context, run launchFunc) {
	id, ok := httpx.ParseID(c, "id")
	if !ok {
		return
	}
	scriptID, ok := httpx.ParseID(c, "scriptId")
	if !ok {
		return
	}
	task, err := run(c.Request.Context(), auth.FromContext(c), id, scriptID)
	if err != nil {
		abortError(c, err)
		return
	}
	links := taskLinks(task, h.statusURL)
	c.Header("Location", links["self"].Href)
	c.JSON(http.StatusAccepted, dto.NewTask(task, links))
}
