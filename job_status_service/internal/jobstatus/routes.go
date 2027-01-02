package jobstatus

import (
	"context"
	"job-status-service/internal/auth"
	"job-status-service/internal/httpx"
	"job-status-service/internal/model"
	"job-status-service/internal/repository"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
)

const basePath = "/api/status"

const tasksPath = basePath + "/tasks"

type Root struct {
	Links httpx.Links `json:"_links"`
}

type Target struct {
	ID   string `json:"id"`
	Type string `json:"type"`
}

type Dependencies struct {
	Validator      auth.TokenValidator
	AllowedOrigins []string
	Users          repository.UserRepository
	Tasks          repository.TaskRepository
	OpenAPI        []byte
}

type Task struct {
	TaskSummary
	IDScript string       `json:"id_script"`
	Date     *time.Time   `json:"date,omitempty" validate:"optional"`
	Message  string       `json:"message,omitempty" validate:"optional"` // scris de executor, ex. "2/2 computers succeeded"
	Results  []TaskResult `json:"results"`
}

// TaskResult: rezultatul pe un calculator tinta (SP, Tabelul 6).
type TaskResult struct {
	IDComp     string     `json:"id_comp"`
	ExitCode   *int       `json:"exit_code"` // null daca scriptul a fost oprit (timeout) sau nu a pornit
	Stdout     string     `json:"stdout"`
	Stderr     string     `json:"stderr"`
	FinishedAt *time.Time `json:"finished_at"`
}

var (
	targetTypes = map[string]string{model.TipCalculator: "computer", model.TipCluster: "cluster"}
	tipOf       = map[string]string{"computer": model.TipCalculator, "cluster": model.TipCluster}
)

type TaskSummary struct {
	ID       string      `json:"id"`
	UserName string      `json:"user_name"`
	Target   Target      `json:"target"`
	State    string      `json:"state"`
	Status   string      `json:"status,omitempty" validate:"optional"`
	Links    httpx.Links `json:"_links"`
}

type Service struct {
	Router *gin.Engine
	poller *poller
}

func New(deps Dependencies) *Service {
	notifications := newHub()
	return &Service{
		Router: newRouter(deps, notifications),
		poller: newPoller(deps.Tasks, notifications, pollInterval),
	}
}

func (s *Service) Poll(ctx context.Context) {
	s.poller.run(ctx)
}

func NewRouter(deps Dependencies) *gin.Engine {
	return newRouter(deps, newHub())
}

func newRouter(deps Dependencies, notifications *hub) *gin.Engine {
	router := httpx.NewEngine()
	router.Use(httpx.CORS(deps.AllowedOrigins))
	router.GET(openAPIPath, serveOpenAPI(deps.OpenAPI))

	api := router.Group(basePath, auth.Middleware(deps.Validator))
	api.GET("", getRoot)

	store := newSessionStore(sessionTTL, time.Now)
	sessions := &sessionHandler{store: store}
	// Notificarile in timp real sunt doar pentru maintainer (L1, Tabelul 2).
	api.POST("/sessions", auth.RequireMaintainer(), sessions.create)

	ws := newNotificationHandler(store, notifications, deps.Users, deps.AllowedOrigins)
	router.GET(sessionsPath+"/:token", ws.connect)

	tasks := &taskHandler{tasks: deps.Tasks, users: deps.Users}
	api.GET("/tasks", tasks.list)
	api.GET("/tasks/:id", tasks.get)

	return router

}

// @Summary Punctul de intrare: link-uri catre toate resursele
// @Security bearerAuth
// @Produce application/problem+json
// @Failure 401 {object} httpx.Problem "Token-ul lipseste sau nu este valid"
// @Header 401 {string} WWW-Authenticate "Bearer"
// @Failure default {object} httpx.Problem "Eroare interna (500) sau serviciu indisponibil (503)"
// @Produce json
// @Success 200 {object} Root "Link-urile catre resurse"
// @Router /api/status [get]
func getRoot(c *gin.Context) {
	links := httpx.Links{
		"self":         {Href: basePath},
		"tasks":        {Href: tasksPath},
		"service-desc": {Href: openAPIPath},
	}
	if auth.FromContext(c).IsMaintainer() {
		links["sessions"] = httpx.Link{Href: sessionsPath, Type: http.MethodPost}
	}
	c.JSON(http.StatusOK, Root{Links: links})
}

func taskHref(id bson.ObjectID) string {
	return tasksPath + "/" + id.Hex()
}

func newTaskSummary(task model.Task, userName string) TaskSummary {
	state := task.State
	if state == "" {
		state = model.TaskPending // SP, Tabelul 6: starea lipsa inseamna pending
	}
	return TaskSummary{
		ID:       task.ID.Hex(),
		UserName: userName,
		Target:   Target{ID: task.Target.ID.Hex(), Type: targetTypes[task.Target.Tip]},
		State:    state,
		Status:   task.Status,
		Links: httpx.Links{
			"self":   {Href: taskHref(task.ID)},
			"parent": {Href: tasksPath},
		},
	}
}

func newTask(task model.Task, userName string) Task {
	representation := Task{
		TaskSummary: newTaskSummary(task, userName),
		IDScript:    task.IDScript.Hex(),
		Message:     task.Message,
		Results:     make([]TaskResult, 0, len(task.Results)),
	}
	if !task.Date.IsZero() {
		representation.Date = &task.Date
	}
	for _, r := range task.Results {
		representation.Results = append(representation.Results, TaskResult{
			IDComp:     r.IDComp.Hex(),
			ExitCode:   r.ExitCode,
			Stdout:     r.Stdout,
			Stderr:     r.Stderr,
			FinishedAt: r.Finished,
		})
	}
	return representation
}
