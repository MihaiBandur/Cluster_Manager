package jobstatus

import (
	"context"
	"job-management-service/internal/auth"
	"job-management-service/internal/dto"
	"job-management-service/internal/httpx"
	"job-management-service/internal/model"
	"job-management-service/internal/repository"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
)

const basePath = "/api/status"

const tasksPath = basePath + "/tasks"

type Target struct {
	ID   string `json:"id"`
	Type string `json:"type"`
}

type Dependencies struct {
	Validator      auth.TokenValidator
	AllowedOrigins []string
	Users          repository.UserRepository
	Tasks          repository.TaskRepository
}

type Task struct {
	TaskSummary
	IDScript string       `json:"id_script"`
	Date     *time.Time   `json:"date,omitempty"`
	Message  string       `json:"message,omitempty"` // scris de executor, ex. "2/2 computers succeeded"
	Results  []TaskResult `json:"results"`
}

// TaskResult: rezultatul pe un calculator tinta (SP, Tabelul 6). IP, hostname si output_truncated
// le scrie executorul din student-kit; le trimitem ca rezultatul sa se poata citi si dupa ce
// calculatorul a fost sters din JMS.
type TaskResult struct {
	IDComp          string     `json:"id_comp"`
	IP              string     `json:"IP"`
	Hostname        string     `json:"hostname,omitempty"`
	Status          string     `json:"status"`
	ExitCode        *int       `json:"exit_code"`
	Stdout          string     `json:"stdout"`
	Stderr          string     `json:"stderr"`
	OutputTruncated bool       `json:"output_truncated"`
	FinishedAt      *time.Time `json:"finished_at"`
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
	Status   string      `json:"status,omitempty"`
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

	api := router.Group(basePath, auth.Middleware(deps.Validator))
	api.GET("", getRoot)

	store := newSessionStore(sessionTTL, time.Now)
	sessions := &sessionHandler{store: store}
	api.POST("/sessions", sessions.create)

	ws := newNotificationHandler(store, notifications, deps.Users, deps.AllowedOrigins)
	router.GET(sessionsPath+"/:token", ws.connect)

	tasks := &taskHandler{tasks: deps.Tasks, users: deps.Users}
	api.GET("/tasks", tasks.list)
	api.GET("/tasks/:id", tasks.get)

	return router

}

func getRoot(c *gin.Context) {
	c.JSON(http.StatusOK, dto.Root{
		Links: httpx.Links{
			"self":     {Href: basePath},
			"tasks":    {Href: tasksPath},
			"sessions": {Href: sessionsPath, Type: http.MethodPost},
		},
	})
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
			IDComp:          r.IDComp.Hex(),
			IP:              r.IP,
			Hostname:        r.Hostname,
			Status:          r.Status,
			ExitCode:        r.ExitCode,
			Stdout:          r.Stdout,
			Stderr:          r.Stderr,
			OutputTruncated: r.OutputTruncated,
			FinishedAt:      r.Finished,
		})
	}
	return representation
}
