package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"job-management-service/internal/auth"
	"job-management-service/internal/dto"
	"job-management-service/internal/executor"
	"job-management-service/internal/files"
	"job-management-service/internal/httpx"
	"job-management-service/internal/repository"
	"job-management-service/internal/service"
)

const basePath = "/api/manager"

type Dependencies struct {
	Validator      auth.TokenValidator
	Accounts       auth.AccountDirectory
	Tx             repository.Transactor
	Scripts        repository.ScriptRepository
	Users          repository.UserRepository
	Computers      repository.ComputerRepository
	Clusters       repository.ClusterRepository
	AllowedOrigins []string
	ScriptFiles    *files.ScriptStore
	Tasks          repository.TaskRepository
	Executor       executor.Dispatcher
	OpenAPI        []byte
	JobStatusURL   string
}

// NewRouter construieste router-ul complet: tratarea erorilor HTTP si rutele serviciului.
func NewRouter(deps Dependencies) *gin.Engine {
	svc := service.New(service.Config{
		Tx:        deps.Tx,
		Scripts:   deps.Scripts,
		Computers: deps.Computers,
		Clusters:  deps.Clusters,
		Users:     deps.Users,
		Tasks:     deps.Tasks,
		Accounts:  deps.Accounts,
		Executor:  deps.Executor,
	})

	router := httpx.NewEngine()

	router.Use(httpx.CORS(deps.AllowedOrigins))
	router.GET(openAPIPath, serveOpenAPI(deps.OpenAPI))
	api := router.Group(basePath, auth.Middleware(deps.Validator))
	// Rutele din acest grup cer in plus rolul de administrator (L3 2.1).
	admin := api.Group("", auth.RequireAdmin())

	api.GET("", rootHandler(deps.JobStatusURL))

	// Scripturi: oricine le poate citi; doar adminul le gestioneaza
	scripts := &scriptHandler{repo: deps.Scripts, svc: svc, files: deps.ScriptFiles}
	api.GET("/scripts", scripts.list)
	api.GET("/scripts/:id", scripts.get)
	admin.POST("/scripts", scripts.create)
	admin.PUT("/scripts/:id", scripts.replace)
	admin.DELETE("/scripts/:id", scripts.delete)

	// Calculatoare: maintainerul vede doar ce i-a fost repartizat, adminul le gestioneaza
	computers := &computerHandler{repo: deps.Computers, svc: svc}
	api.GET("/computers", computers.list)
	api.GET("/computers/:id", computers.get)
	admin.POST("/computers", computers.create)
	admin.PUT("/computers/:id", computers.replace)
	admin.DELETE("/computers/:id", computers.delete)
	// Scripturile instalate
	api.GET("/computers/:id/scripts", computers.listScripts)
	api.GET("/computers/:id/scripts/:scriptId", computers.getScript)
	admin.PUT("/computers/:id/scripts/:scriptId", computers.installScript)
	admin.DELETE("/computers/:id/scripts/:scriptId", computers.uninstallScript)
	// Maintainerii asignati
	computerUsers := computerAssignments(svc)
	admin.GET("/computers/:id/users", computerUsers.listUsers)
	admin.GET("/computers/:id/users/:id_user_grpc", computerUsers.getUser)
	admin.PUT("/computers/:id/users/:id_user_grpc", computerUsers.assignUser)
	admin.DELETE("/computers/:id/users/:id_user_grpc", computerUsers.unassignUser)

	// Clustere: aceleasi reguli ca la calculatoare.
	clusters := &clusterHandler{repo: deps.Clusters, svc: svc}
	api.GET("/clusters", clusters.list)
	api.GET("/clusters/:id", clusters.get)
	admin.POST("/clusters", clusters.create)
	admin.PUT("/clusters/:id", clusters.replace)
	admin.DELETE("/clusters/:id", clusters.delete)
	// Calculatoarele din cluster
	api.GET("/clusters/:id/computers", clusters.listComputers)
	api.GET("/clusters/:id/computers/:computerId", clusters.getComputer)
	admin.PUT("/clusters/:id/computers/:computerId", clusters.addComputer)
	admin.DELETE("/clusters/:id/computers/:computerId", clusters.removeComputer)
	// Scripturile clusterului : instalarea si revocarea se aplica tuturor calculatoarelor lui.
	api.GET("/clusters/:id/scripts", clusters.listScripts)
	api.GET("/clusters/:id/scripts/:scriptId", clusters.getScript)
	admin.PUT("/clusters/:id/scripts/:scriptId", clusters.installScript)
	admin.DELETE("/clusters/:id/scripts/:scriptId", clusters.uninstallScript)
	// Maintainerii asignati
	clusterUsers := clusterAssignments(svc)
	admin.GET("/clusters/:id/users", clusterUsers.listUsers)
	admin.GET("/clusters/:id/users/:id_user_grpc", clusterUsers.getUser)
	admin.PUT("/clusters/:id/users/:id_user_grpc", clusterUsers.assignUser)
	admin.DELETE("/clusters/:id/users/:id_user_grpc", clusterUsers.unassignUser)

	// Task-uri: maintainerul porneste rularea unui script instalat pe un calculator al lui
	//Lista si starea task-urilor: adminul vede tot, maintainerul doar ale lui.
	tasks := &taskHandler{svc: svc, statusURL: deps.JobStatusURL}
	maintainer := api.Group("", auth.RequireMaintainer())
	maintainer.POST("/computers/:id/scripts/:scriptId/tasks", tasks.launchOnComputer)
	maintainer.POST("/clusters/:id/scripts/:scriptId/tasks", tasks.launchOnCluster)

	// Gestiunea utilizatorilor e doar a adminului (SP 1.3).
	users := &userHandler{repo: deps.Users, accounts: deps.Accounts, svc: svc}
	admin.GET("/users", users.list)
	admin.GET("/users/:id", users.get)
	admin.POST("/users", users.create)
	admin.PUT("/users/:id", users.replace)
	admin.DELETE("/users/:id", users.delete)

	return router
}

// @Summary Punctul de intrare: link-uri catre toate colectiile
// @Security bearerAuth
// @Produce application/problem+json
// @Failure 401 {object} httpx.Problem "Token-ul lipseste sau nu este valid"
// @Header 401 {string} WWW-Authenticate "Bearer"
// @Failure default {object} httpx.Problem "Eroare interna (500) sau serviciu indisponibil (503)"
// @Produce json
// @Success 200 {object} dto.Root "Link-urile catre colectii"
// @Router /api/manager [get]
func rootHandler(statusURL string) gin.HandlerFunc {
	return func(c *gin.Context) {
		links := httpx.Links{
			"self":         {Href: basePath},
			"scripts":      {Href: basePath + "/scripts"},
			"computers":    {Href: basePath + "/computers"},
			"clusters":     {Href: basePath + "/clusters"},
			"tasks":        {Href: statusTasksHref(statusURL)},
			"service-desc": {Href: openAPIPath},
		}

		if auth.FromContext(c).IsAdmin() {
			links["users"] = httpx.Link{Href: basePath + "/users"}
		}
		c.JSON(http.StatusOK, dto.Root{Links: links})
	}
}
