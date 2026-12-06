package jobstatus

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"

	"job-management-service/internal/auth"
	"job-management-service/internal/httpx"
	"job-management-service/internal/model"
	"job-management-service/internal/repository"
)

var (
	taskStates   = []string{model.TaskPending, model.TaskActive, model.TaskFinished}
	taskStatuses = []string{"succeeded", "failed", "partial", "error"}
	targetNames  = []string{"computer", "cluster"}
)

type taskHandler struct {
	tasks repository.TaskRepository
	users repository.UserRepository
}

func (h *taskHandler) list(c *gin.Context) {
	page, ok := httpx.ParsePage(c)
	if !ok {
		return
	}
	filter, ok := parseTaskFilter(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	owner, restricted, err := resolveOwner(ctx, h.users, auth.FromContext(c))
	if err != nil {
		abortError(c, err)
		return
	}
	if restricted {
		filter.UserID = &owner
	}

	tasks, total, err := h.tasks.Find(ctx, filter, page.Offset(), page.Size)
	if err != nil {
		abortError(c, err)
		return
	}
	names, err := h.userNames(ctx, tasks)
	if err != nil {
		abortError(c, err)
		return
	}
	items := make([]TaskSummary, 0, len(tasks))
	for _, task := range tasks {
		items = append(items, newTaskSummary(task, names[task.IDUser]))
	}
	body := httpx.NewCollection(items, page, total, c.Request.URL)
	body.Links["parent"] = httpx.Link{Href: basePath}
	c.JSON(http.StatusOK, body)
}

func (h *taskHandler) get(c *gin.Context) {
	id, ok := httpx.ParseID(c, "id")
	if !ok {
		return
	}
	ctx := c.Request.Context()
	task, err := h.tasks.Get(ctx, id)
	if err != nil {
		abortError(c, err)
		return
	}
	owner, restricted, err := resolveOwner(ctx, h.users, auth.FromContext(c))
	if err != nil {
		abortError(c, err)
		return
	}
	if restricted && task.IDUser != owner {
		httpx.AbortWithProblem(c, http.StatusForbidden, "Task-ul apartine altui utilizator.")
		return
	}
	names, err := h.userNames(ctx, []model.Task{task})
	if err != nil {
		abortError(c, err)
		return
	}
	c.JSON(http.StatusOK, newTask(task, names[task.IDUser]))
}

func resolveOwner(ctx context.Context, users repository.UserRepository, identity auth.Identity) (owner bson.ObjectID, restricted bool, err error) {
	if identity.IsAdmin() {
		return bson.ObjectID{}, false, nil
	}
	user, err := users.FindByGRPCID(ctx, identity.UID)
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return bson.ObjectID{}, true, nil
	case err != nil:
		return bson.ObjectID{}, true, err
	}
	return user.ID, true, nil
}

func (h *taskHandler) userNames(ctx context.Context, tasks []model.Task) (map[bson.ObjectID]string, error) {
	ids := make([]bson.ObjectID, 0, len(tasks))
	for _, task := range tasks {
		ids = append(ids, task.IDUser)
	}
	users, err := h.users.GetMany(ctx, ids)
	if err != nil {
		return nil, err
	}
	names := make(map[bson.ObjectID]string, len(users))
	for _, user := range users {
		names[user.ID] = user.UserName
	}
	return names, nil
}

func parseTaskFilter(c *gin.Context) (repository.TaskFilter, bool) {
	var fields []httpx.FieldError
	filter := repository.TaskFilter{
		State:     queryEnum(c, "state", taskStates, &fields),
		Status:    queryEnum(c, "status", taskStatuses, &fields),
		TargetTip: tipOf[queryEnum(c, "target_type", targetNames, &fields)],
	}
	if len(fields) > 0 {
		httpx.AbortWithFields(c, http.StatusBadRequest, "Filtrele sunt invalide.", fields)
		return repository.TaskFilter{}, false
	}
	return filter, true
}

func queryEnum(c *gin.Context, name string, allowed []string, fields *[]httpx.FieldError) string {
	value, present := c.GetQuery(name)
	if !present {
		return ""
	}
	if !slices.Contains(allowed, value) {
		*fields = append(*fields, httpx.FieldError{Field: name, Message: "valori permise: " + strings.Join(allowed, ", ")})
		return ""
	}
	return value
}
