package jobstatus

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"

	"job-status-service/internal/auth"
	"job-status-service/internal/httpx"
	"job-status-service/internal/model"
	"job-status-service/internal/repository"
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

// @Summary Lista task-urilor, cele mai noi primele; maintainerul le vede doar pe ale lui
// @Security bearerAuth
// @Param state query string false "Doar task-urile aflate in aceasta stare" enums(pending,active,finished)
// @Param status query string false "Doar task-urile terminate cu acest rezultat" enums(succeeded,failed,partial,error)
// @Param target_type query string false "Doar task-urile lansate pe un calculator sau pe un cluster" enums(computer,cluster)
// @Param page query int false "Numarul paginii" minimum(1) maximum(2147483647) default(1)
// @Param items_per_page query int false "Numarul de elemente pe pagina" minimum(1) maximum(100) default(10)
// @Produce application/problem+json
// @Failure 400 {object} httpx.Problem "Filtrele sau parametrii de paginare nu sunt valizi"
// @Failure 401 {object} httpx.Problem "Token-ul lipseste sau nu este valid"
// @Header 401 {string} WWW-Authenticate "Bearer"
// @Failure default {object} httpx.Problem "Eroare interna (500) sau serviciu indisponibil (503)"
// @Produce json
// @Success 200 {object} httpx.Collection[TaskSummary] "O pagina de task-uri, fara rezultatele rularii"
// @Router /api/status/tasks [get]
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

// @Summary Un task, cu rezultatul de pe fiecare calculator
// @Security bearerAuth
// @Param id path string true "Id-ul task-ului (ObjectID, 24 de caractere hexazecimale)" minlength(24) maxlength(24)
// @Produce application/problem+json
// @Failure 400 {object} httpx.Problem "Id-ul din adresa nu este valid"
// @Failure 401 {object} httpx.Problem "Token-ul lipseste sau nu este valid"
// @Header 401 {string} WWW-Authenticate "Bearer"
// @Failure 403 {object} httpx.Problem "Task-ul apartine altui utilizator"
// @Failure 404 {object} httpx.Problem "Task-ul nu exista"
// @Failure default {object} httpx.Problem "Eroare interna (500) sau serviciu indisponibil (503)"
// @Produce json
// @Success 200 {object} Task "Task-ul"
// @Router /api/status/tasks/{id} [get]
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
