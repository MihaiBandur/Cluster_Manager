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

// taskHandler este controller-ul pentru rularea scripturilor (L3 2.2, SP 1.3).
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
// Raspunsul e 202 Accepted (RFC 9110, 15.3.3): cererea a fost acceptata, dar rularea abia
// incepe. Location si self duc la task, care e "monitorul de stare" cerut de RFC.
func (h *taskHandler) launchOnComputer(c *gin.Context) {
	h.launch(c, h.svc.LaunchOnComputer)
}

// launchOnCluster: POST /clusters/:id/scripts/:scriptId/tasks (pe toate calculatoarele).
func (h *taskHandler) launchOnCluster(c *gin.Context) {
	h.launch(c, h.svc.LaunchOnCluster)
}

type launchFunc func(ctx context.Context, identity auth.Identity, targetID, scriptID bson.ObjectID) (model.Task, error)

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
