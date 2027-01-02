package handler

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"

	"job-management-service/internal/auth"
	"job-management-service/internal/dto"
	"job-management-service/internal/httpx"
	"job-management-service/internal/model"
	"job-management-service/internal/service"
)

// Asignarea maintainerilor pe calculatoare si clustere operatoe facuta doar de admin
//
//	GET/PUT/DELETE /computers/:id/users[/:id_user_grpc]
//	GET/PUT/DELETE /clusters/:id/users[/:id_user_grpc]
//
// Rutele sunt aceleasi pentru calculatoare si clustere; assignmentHandler primeste
// operatiile din service potrivite pentru una sau alta.
type assignmentHandler struct {
	ownerPath string // computersPath sau clustersPath
	list      func(ctx context.Context, ownerID bson.ObjectID, offset, limit int) ([]model.User, int, error)
	get       func(ctx context.Context, ownerID bson.ObjectID, uid string) (model.User, error)
	assign    func(ctx context.Context, token string, ownerID bson.ObjectID, uid, username string) (bool, error)
	unassign  func(ctx context.Context, ownerID bson.ObjectID, uid string) error
}

func computerAssignments(svc *service.Service) *assignmentHandler {
	return &assignmentHandler{
		ownerPath: computersPath,
		list:      svc.ComputerUsers,
		get:       svc.ComputerUser,
		assign:    svc.AssignToComputer,
		unassign:  svc.UnassignFromComputer,
	}
}

func clusterAssignments(svc *service.Service) *assignmentHandler {
	return &assignmentHandler{
		ownerPath: clustersPath,
		list:      svc.ClusterUsers,
		get:       svc.ClusterUser,
		assign:    svc.AssignToCluster,
		unassign:  svc.UnassignFromCluster,
	}
}

func (h *assignmentHandler) subPath(c *gin.Context) string {
	return h.ownerPath + "/" + c.Param("id") + "/users"
}

// parseUID ia din adresa uid-ul contului din A&A Services (L3 2.1: {id_user_grpc})
func parseUID(c *gin.Context) (string, bool) {
	uid, ok := dto.CanonicalUID(c.Param("id_user_grpc"))
	if !ok {
		httpx.AbortWithFields(c, http.StatusBadRequest, "Identificatorul din adresa nu este valid.", []httpx.FieldError{{
			Field:   "id_user_grpc",
			Message: "trebuie sa fie un UUID: uid-ul contului din A&A Services",
		}})
	}
	return uid, ok
}

// userLinks: asignarea se adreseaza cu uid-ul din A&A, iar documentul din /users cu ObjectID-ul lui
func (h *assignmentHandler) userLinks(c *gin.Context, user model.User) httpx.Links {
	self := h.subPath(c) + "/" + user.IDUserGRPC
	return httpx.Links{
		"self":   {Href: self},
		"parent": {Href: h.subPath(c)},
		"user":   {Href: usersPath + "/" + user.ID.Hex()},
		"delete": {Href: self, Type: http.MethodDelete},
	}
}

//maintaneri pe un calculator sau cluster

// @Summary Maintainerii asignati
// @Security bearerAuth[admin]
// @Param id path string true "Id-ul calculatorului sau al clusterului (ObjectID, 24 de caractere hexazecimale)" minlength(24) maxlength(24)
// @Param page query int false "Numarul paginii" minimum(1) maximum(2147483647) default(1)
// @Param items_per_page query int false "Numarul de elemente pe pagina" minimum(1) maximum(100) default(10)
// @Produce application/problem+json
// @Failure 400 {object} httpx.Problem "Id-ul sau parametrii de paginare nu sunt valizi"
// @Failure 401 {object} httpx.Problem "Token-ul lipseste sau nu este valid"
// @Header 401 {string} WWW-Authenticate "Bearer"
// @Failure 403 {object} httpx.Problem "Doar administratorul are acces"
// @Failure 404 {object} httpx.Problem "Calculatorul sau clusterul nu exista"
// @Failure default {object} httpx.Problem "Eroare interna (500) sau serviciu indisponibil (503)"
// @Produce json
// @Success 200 {object} httpx.Collection[dto.User] "O pagina de maintaineri"
// @Router /api/manager/computers/{id}/users [get]
// @Router /api/manager/clusters/{id}/users [get]
func (h *assignmentHandler) listUsers(c *gin.Context) {
	id, ok := httpx.ParseID(c, "id") //id-ul clusterului sau al calcutorului
	if !ok {
		return
	}

	//parsam elementele de pe o pagina
	page, ok := httpx.ParsePage(c)
	if !ok {
		return
	}
	users, total, err := h.list(c.Request.Context(), id, page.Offset(), page.Size)
	if err != nil {
		abortError(c, err)
		return
	}

	items := make([]dto.User, 0, len(users))
	for _, user := range users {
		items = append(items, dto.NewUser(user, h.userLinks(c, user)))
	}
	body := httpx.NewCollection(items, page, total, c.Request.URL)
	addSubCollectionLinks(body.Links, h.ownerPath+"/"+id.Hex(), h.subPath(c), "id_user_grpc", auth.FromContext(c))
	c.JSON(http.StatusOK, body)
}

// @Summary Un maintainer asignat
// @Security bearerAuth[admin]
// @Param id path string true "Id-ul calculatorului sau al clusterului (ObjectID, 24 de caractere hexazecimale)" minlength(24) maxlength(24)
// @Param id_user_grpc path string true "Uid-ul contului din A&A Services (UUID)" minlength(36) maxlength(36)
// @Produce application/problem+json
// @Failure 400 {object} httpx.Problem "Un id din adresa nu este valid"
// @Failure 401 {object} httpx.Problem "Token-ul lipseste sau nu este valid"
// @Header 401 {string} WWW-Authenticate "Bearer"
// @Failure 403 {object} httpx.Problem "Doar administratorul are acces"
// @Failure 404 {object} httpx.Problem "Calculatorul sau clusterul nu exista, ori utilizatorul nu este asignat lui"
// @Failure default {object} httpx.Problem "Eroare interna (500) sau serviciu indisponibil (503)"
// @Produce json
// @Success 200 {object} dto.User "Maintainerul"
// @Router /api/manager/computers/{id}/users/{id_user_grpc} [get]
// @Router /api/manager/clusters/{id}/users/{id_user_grpc} [get]
func (h *assignmentHandler) getUser(c *gin.Context) {
	id, ok := httpx.ParseID(c, "id")
	if !ok {
		return
	}
	uid, ok := parseUID(c)
	if !ok {
		return
	}
	user, err := h.get(c.Request.Context(), id, uid)
	if err != nil {
		abortError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.NewUser(user, h.userLinks(c, user)))
}

// assignUser: PUT .../users/:id_user_grpc cu {"username"} -> 201 sau 204 (L3 2.1). La prima asignare
// creeaza si documentul din users (SP 1.3). 404 daca lipseste calculatorul, clusterul sau contul;
// 409 daca contul nu e de maintainer sau are alt nume; 503 daca A&A e oprit.
//
// @Summary Asigneaza un maintainer; la prima asignare il adauga si in users
// @Security bearerAuth[admin]
// @Accept json
// @Param id path string true "Id-ul calculatorului sau al clusterului (ObjectID, 24 de caractere hexazecimale)" minlength(24) maxlength(24)
// @Param id_user_grpc path string true "Uid-ul contului din A&A Services (UUID)" minlength(36) maxlength(36)
// @Param request body dto.AssignmentRequest true "Numele de utilizator al maintainerului"
// @Produce application/problem+json
// @Failure 400 {object} httpx.Problem "Un id din adresa nu este valid, corpul lipseste sau nu este JSON valid"
// @Failure 401 {object} httpx.Problem "Token-ul lipseste sau nu este valid"
// @Header 401 {string} WWW-Authenticate "Bearer"
// @Failure 403 {object} httpx.Problem "Doar administratorul are acces"
// @Failure 404 {object} httpx.Problem "Calculatorul, clusterul sau contul din A&A Services nu exista"
// @Failure 409 {object} httpx.Problem "Contul nu are rolul de maintainer sau are alt nume de utilizator"
// @Failure 413 {object} httpx.Problem "Corpul cererii depaseste 1 MiB"
// @Failure 415 {object} httpx.Problem "Corpul cererii nu este JSON"
// @Header 415 {string} Accept "application/json"
// @Failure 422 {object} httpx.Problem "Campuri lipsa, necunoscute sau gresite"
// @Failure default {object} httpx.Problem "Eroare interna (500) sau serviciu indisponibil (503)"
// @Produce json
// @Success 201 {object} dto.User "Maintainerul a fost asignat"
// @Success 204 "Maintainerul era deja asignat"
// @Router /api/manager/computers/{id}/users/{id_user_grpc} [put]
// @Router /api/manager/clusters/{id}/users/{id_user_grpc} [put]
func (h *assignmentHandler) assignUser(c *gin.Context) {
	id, ok := httpx.ParseID(c, "id")
	if !ok {
		return
	}
	uid, ok := parseUID(c)
	if !ok {
		return
	}
	var req dto.AssignmentRequest
	if !httpx.DecodeJSON(c, &req) {
		return
	}
	created, err := h.assign(c.Request.Context(), auth.TokenFromContext(c), id, uid, *req.Username)
	if err != nil {
		abortError(c, err)
		return
	}
	if !created {
		c.Status(http.StatusNoContent)
		return
	}
	user, err := h.get(c.Request.Context(), id, uid)
	if err != nil {
		abortError(c, err)
		return
	}
	c.JSON(http.StatusCreated, dto.NewUser(user, h.userLinks(c, user)))
}

// unassignUser: DELETE .../users/:id_user_grpc -> 204 (SP 1.3: "revoca utilizatori din rolul de maintainer").
//
// @Summary Revoca un maintainer
// @Security bearerAuth[admin]
// @Param id path string true "Id-ul calculatorului sau al clusterului (ObjectID, 24 de caractere hexazecimale)" minlength(24) maxlength(24)
// @Param id_user_grpc path string true "Uid-ul contului din A&A Services (UUID)" minlength(36) maxlength(36)
// @Produce application/problem+json
// @Failure 400 {object} httpx.Problem "Un id din adresa nu este valid"
// @Failure 401 {object} httpx.Problem "Token-ul lipseste sau nu este valid"
// @Header 401 {string} WWW-Authenticate "Bearer"
// @Failure 403 {object} httpx.Problem "Doar administratorul are acces"
// @Failure 404 {object} httpx.Problem "Calculatorul sau clusterul nu exista, ori utilizatorul nu este asignat lui"
// @Failure default {object} httpx.Problem "Eroare interna (500) sau serviciu indisponibil (503)"
// @Success 204 "Maintainerul a fost revocat"
// @Router /api/manager/computers/{id}/users/{id_user_grpc} [delete]
// @Router /api/manager/clusters/{id}/users/{id_user_grpc} [delete]
func (h *assignmentHandler) unassignUser(c *gin.Context) {
	id, ok := httpx.ParseID(c, "id")
	if !ok {
		return
	}
	uid, ok := parseUID(c)
	if !ok {
		return
	}
	if err := h.unassign(c.Request.Context(), id, uid); err != nil {
		abortError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
