package handler

import (
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"job-management-service/internal/auth"
	"job-management-service/internal/dto"
	"job-management-service/internal/httpx"
	"job-management-service/internal/model"
	"job-management-service/internal/repository"
	"job-management-service/internal/service"
)

const usersPath = basePath + "/users"

// userHandler este controller-ul pentru /users. Toate rutele sunt doar pentru admin.
type userHandler struct {
	repo     repository.UserRepository
	accounts auth.AccountDirectory
	svc      *service.Service
}

// toModel verifica in A&A Services ca uid-ul exista si copiaza numele de utilizator
// (SP, Tabelul 2: id_user_grpc si userName trebuie sa existe in baza SQL).
// Daca nu reuseste, raspunde cu eroarea potrivita si intoarce false.
func (h *userHandler) toModel(c *gin.Context, req *dto.UserRequest) (model.User, bool) {
	account, err := h.accounts.FindAccount(c.Request.Context(), auth.TokenFromContext(c), req.UID())
	switch {
	case err == nil:
		return req.ToModel(account.Username), true
	case errors.Is(err, auth.ErrAccountNotFound):
		// Referinta catre o resursa inexistenta valoare nepermisa
		httpx.AbortWithFields(c, http.StatusUnprocessableEntity, "Unele campuri au valori care nu sunt admise.", []httpx.FieldError{{
			Field:   "id_user_grpc",
			Message: "nu exista niciun cont cu acest uid in a&a service",
		}})
	case errors.Is(err, auth.ErrUnavailable):
		log.Printf("ListUsers: %v", err)
		httpx.AbortWithProblem(c, http.StatusServiceUnavailable, "Serviciul de autentificare nu este disponibil momentan.")
	default:
		log.Printf("ListUsers: %v", err)
		httpx.AbortWithProblem(c, http.StatusInternalServerError, "Eroare interna a serverului.")
	}
	return model.User{}, false
}

// @Summary Lista utilizatorilor
// @Security bearerAuth[admin]
// @Param page query int false "Numarul paginii" minimum(1) maximum(2147483647) default(1)
// @Param items_per_page query int false "Numarul de elemente pe pagina" minimum(1) maximum(100) default(10)
// @Produce application/problem+json
// @Failure 400 {object} httpx.Problem "Parametrii de paginare nu sunt valizi"
// @Failure 401 {object} httpx.Problem "Token-ul lipseste sau nu este valid"
// @Header 401 {string} WWW-Authenticate "Bearer"
// @Failure 403 {object} httpx.Problem "Doar administratorul are acces"
// @Failure default {object} httpx.Problem "Eroare interna (500) sau serviciu indisponibil (503)"
// @Produce json
// @Success 200 {object} httpx.Collection[dto.User] "O pagina de utilizatori"
// @Router /api/manager/users [get]
func (h *userHandler) list(c *gin.Context) {
	page, ok := httpx.ParsePage(c)
	if !ok {
		return
	}
	users, total, err := h.repo.List(c.Request.Context(), page.Offset(), page.Size)
	if err != nil {
		abortError(c, err)
		return
	}

	identity := auth.FromContext(c)
	items := make([]dto.User, 0, len(users))
	for _, user := range users {
		items = append(items, dto.NewUser(user, itemLinks(usersPath, user.ID, identity)))
	}
	body := httpx.NewCollection(items, page, total, c.Request.URL)
	addCollectionLinks(body.Links, usersPath, identity)
	c.JSON(http.StatusOK, body)
}

// @Summary Un utilizator
// @Security bearerAuth[admin]
// @Param id path string true "Id-ul utilizatorului (ObjectID, 24 de caractere hexazecimale)" minlength(24) maxlength(24)
// @Produce application/problem+json
// @Failure 400 {object} httpx.Problem "Id-ul din adresa nu este valid"
// @Failure 401 {object} httpx.Problem "Token-ul lipseste sau nu este valid"
// @Header 401 {string} WWW-Authenticate "Bearer"
// @Failure 403 {object} httpx.Problem "Doar administratorul are acces"
// @Failure 404 {object} httpx.Problem "Utilizatorul nu exista"
// @Failure default {object} httpx.Problem "Eroare interna (500) sau serviciu indisponibil (503)"
// @Produce json
// @Success 200 {object} dto.User "Utilizatorul"
// @Router /api/manager/users/{id} [get]
func (h *userHandler) get(c *gin.Context) {
	id, ok := httpx.ParseID(c, "id")
	if !ok {
		return
	}
	user, err := h.repo.Get(c.Request.Context(), id)
	if err != nil {
		abortError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.NewUser(user, itemLinks(usersPath, user.ID, auth.FromContext(c))))
}

// create: POST /users -> 201 + Location; 422 daca uid-ul nu exista in A&A; 409 daca e deja adaugat.
//
// @Summary Adauga un utilizator pentru un cont existent in A&A Services
// @Security bearerAuth[admin]
// @Accept json
// @Param request body dto.UserRequest true "Uid-ul contului din A&A Services"
// @Produce application/problem+json
// @Failure 400 {object} httpx.Problem "Corpul cererii lipseste sau nu este JSON valid"
// @Failure 401 {object} httpx.Problem "Token-ul lipseste sau nu este valid"
// @Header 401 {string} WWW-Authenticate "Bearer"
// @Failure 403 {object} httpx.Problem "Doar administratorul are acces"
// @Failure 409 {object} httpx.Problem "Contul este deja adaugat"
// @Failure 413 {object} httpx.Problem "Corpul cererii depaseste 1 MiB"
// @Failure 415 {object} httpx.Problem "Corpul cererii nu este JSON"
// @Header 415 {string} Accept "application/json"
// @Failure 422 {object} httpx.Problem "Campuri lipsa, necunoscute sau gresite, ori cont inexistent in A&A Services"
// @Failure default {object} httpx.Problem "Eroare interna (500) sau serviciu indisponibil (503)"
// @Produce json
// @Success 201 {object} dto.User "Utilizatorul adaugat"
// @Header 201 {string} Location "Adresa utilizatorului"
// @Router /api/manager/users [post]
func (h *userHandler) create(c *gin.Context) {
	var req dto.UserRequest
	if !httpx.DecodeJSON(c, &req) {
		return
	}
	user, ok := h.toModel(c, &req)
	if !ok {
		return
	}
	user, err := h.repo.Create(c.Request.Context(), user)
	if err != nil {
		abortError(c, err)
		return
	}
	links := itemLinks(usersPath, user.ID, auth.FromContext(c))
	c.Header("Location", links["self"].Href)
	c.JSON(http.StatusCreated, dto.NewUser(user, links))
}

// replace: PUT /users/:id -> 204 sau 201. Reface userName din A&A Services; asignarile raman.
//
// @Summary Inlocuieste contul unui utilizator; il creeaza daca nu exista
// @Security bearerAuth[admin]
// @Accept json
// @Param id path string true "Id-ul utilizatorului (ObjectID, 24 de caractere hexazecimale)" minlength(24) maxlength(24)
// @Param request body dto.UserRequest true "Uid-ul contului din A&A Services"
// @Produce application/problem+json
// @Failure 400 {object} httpx.Problem "Id-ul nu este valid, corpul lipseste sau nu este JSON valid"
// @Failure 401 {object} httpx.Problem "Token-ul lipseste sau nu este valid"
// @Header 401 {string} WWW-Authenticate "Bearer"
// @Failure 403 {object} httpx.Problem "Doar administratorul are acces"
// @Failure 409 {object} httpx.Problem "Contul apartine altui utilizator"
// @Failure 413 {object} httpx.Problem "Corpul cererii depaseste 1 MiB"
// @Failure 415 {object} httpx.Problem "Corpul cererii nu este JSON"
// @Header 415 {string} Accept "application/json"
// @Failure 422 {object} httpx.Problem "Campuri lipsa, necunoscute sau gresite, ori cont inexistent in A&A Services"
// @Failure default {object} httpx.Problem "Eroare interna (500) sau serviciu indisponibil (503)"
// @Produce json
// @Success 201 {object} dto.User "Utilizatorul a fost creat"
// @Success 204 "Utilizatorul a fost inlocuit"
// @Router /api/manager/users/{id} [put]
func (h *userHandler) replace(c *gin.Context) {
	id, ok := httpx.ParseID(c, "id")
	if !ok {
		return
	}
	var req dto.UserRequest
	if !httpx.DecodeJSON(c, &req) {
		return
	}
	user, ok := h.toModel(c, &req)
	if !ok {
		return
	}
	user.ID = id
	created, err := h.repo.Replace(c.Request.Context(), user)
	if err != nil {
		abortError(c, err)
		return
	}
	if !created {
		c.Status(http.StatusNoContent)
		return
	}
	c.JSON(http.StatusCreated, dto.NewUser(user, itemLinks(usersPath, user.ID, auth.FromContext(c))))
}

// delete: DELETE /users/:id sterge documentul din MongoDB si asignarile lui de pe calculatoare
// si clustere; contul din A&A Services ramane (se dezactiveaza acolo, cu DeactivateAccount).
//
// @Summary Sterge un utilizator si asignarile lui; contul din A&A Services ramane
// @Security bearerAuth[admin]
// @Param id path string true "Id-ul utilizatorului (ObjectID, 24 de caractere hexazecimale)" minlength(24) maxlength(24)
// @Produce application/problem+json
// @Failure 400 {object} httpx.Problem "Id-ul din adresa nu este valid"
// @Failure 401 {object} httpx.Problem "Token-ul lipseste sau nu este valid"
// @Header 401 {string} WWW-Authenticate "Bearer"
// @Failure 403 {object} httpx.Problem "Doar administratorul are acces"
// @Failure 404 {object} httpx.Problem "Utilizatorul nu exista"
// @Failure default {object} httpx.Problem "Eroare interna (500) sau serviciu indisponibil (503)"
// @Produce json
// @Success 200 {object} dto.User "Ultima reprezentare a utilizatorului"
// @Router /api/manager/users/{id} [delete]
func (h *userHandler) delete(c *gin.Context) {
	id, ok := httpx.ParseID(c, "id")
	if !ok {
		return
	}
	user, err := h.svc.DeleteUser(c.Request.Context(), id)
	if err != nil {
		abortError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.NewUser(user, deletedLinks(usersPath)))
}
