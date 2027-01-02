package handler

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"job-management-service/internal/auth"
	"job-management-service/internal/dto"
	"job-management-service/internal/files"
	"job-management-service/internal/httpx"
	"job-management-service/internal/repository"
	"job-management-service/internal/service"
)

const scriptsPath = basePath + "/scripts"

// scriptHandler este controller-ul pentru /scripts
type scriptHandler struct {
	repo  repository.ScriptRepository
	svc   *service.Service
	files *files.ScriptStore // fisierele incarcate prin upload
}

// list: GET /scripts?page=&items_per_page= -
//
// @Summary Lista scripturilor
// @Security bearerAuth
// @Param page query int false "Numarul paginii" minimum(1) maximum(2147483647) default(1)
// @Param items_per_page query int false "Numarul de elemente pe pagina" minimum(1) maximum(100) default(10)
// @Produce application/problem+json
// @Failure 400 {object} httpx.Problem "Parametrii de paginare nu sunt valizi"
// @Failure 401 {object} httpx.Problem "Token-ul lipseste sau nu este valid"
// @Header 401 {string} WWW-Authenticate "Bearer"
// @Failure default {object} httpx.Problem "Eroare interna (500) sau serviciu indisponibil (503)"
// @Produce json
// @Success 200 {object} httpx.Collection[dto.Script] "O pagina de scripturi"
// @Router /api/manager/scripts [get]
func (h *scriptHandler) list(c *gin.Context) {
	page, ok := httpx.ParsePage(c)
	if !ok {
		return
	}
	scripts, total, err := h.repo.List(c.Request.Context(), page.Offset(), page.Size)
	if err != nil {
		abortError(c, err)
		return
	}

	identity := auth.FromContext(c)
	items := make([]dto.Script, 0, len(scripts))
	for _, script := range scripts {
		items = append(items, dto.NewScript(script, itemLinks(scriptsPath, script.ID, identity)))
	}
	body := httpx.NewCollection(items, page, total, c.Request.URL)
	addCollectionLinks(body.Links, scriptsPath, identity)
	c.JSON(http.StatusOK, body)
}

// get: GET /scripts/:id -> 200 sau 404.
//
// @Summary Un script
// @Security bearerAuth
// @Param id path string true "Id-ul scriptului (ObjectID, 24 de caractere hexazecimale)" minlength(24) maxlength(24)
// @Produce application/problem+json
// @Failure 400 {object} httpx.Problem "Id-ul din adresa nu este valid"
// @Failure 401 {object} httpx.Problem "Token-ul lipseste sau nu este valid"
// @Header 401 {string} WWW-Authenticate "Bearer"
// @Failure 404 {object} httpx.Problem "Scriptul nu exista"
// @Failure default {object} httpx.Problem "Eroare interna (500) sau serviciu indisponibil (503)"
// @Produce json
// @Success 200 {object} dto.Script "Scriptul"
// @Router /api/manager/scripts/{id} [get]
func (h *scriptHandler) get(c *gin.Context) {
	id, ok := httpx.ParseID(c, "id")
	if !ok {
		return
	}
	script, err := h.repo.Get(c.Request.Context(), id)
	if err != nil {
		abortError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.NewScript(script, itemLinks(scriptsPath, script.ID, auth.FromContext(c))))
}

// create: POST /scripts -> 201 + Location + reprezentarea
// Serverul alege id-ul, de aceea folosim POST
//
// @Summary Adauga un script: cu fisierul lui (multipart) sau pentru un fisier aflat deja pe server (JSON)
// @Security bearerAuth[admin]
// @Accept json,mpfd
// @Param request body dto.ScriptRequest true "Scriptul; is_active este optional (implicit false)"
// @Param name formData string true "Numele scriptului"
// @Param store_comp formData string true "Calea absoluta unde ajunge scriptul pe calculator"
// @Param is_active formData bool false "Daca scriptul poate fi rulat (implicit false)"
// @Param file formData file true "Fisierul scriptului: text UTF-8, cel mult 1 MiB"
// @Produce application/problem+json
// @Failure 400 {object} httpx.Problem "Corpul cererii lipseste sau nu poate fi citit"
// @Failure 401 {object} httpx.Problem "Token-ul lipseste sau nu este valid"
// @Header 401 {string} WWW-Authenticate "Bearer"
// @Failure 403 {object} httpx.Problem "Doar administratorul are acces"
// @Failure 413 {object} httpx.Problem "Corpul sau fisierul depaseste 1 MiB"
// @Failure 415 {object} httpx.Problem "Corpul nu este nici JSON, nici multipart, sau fisierul nu este text"
// @Header 415 {string} Accept "application/json, multipart/form-data"
// @Failure 422 {object} httpx.Problem "Campuri lipsa, necunoscute sau cu valori nepermise"
// @Failure default {object} httpx.Problem "Eroare interna (500) sau serviciu indisponibil (503)"
// @Produce json
// @Success 201 {object} dto.Script "Scriptul adaugat"
// @Header 201 {string} Location "Adresa scriptului"
// @Router /api/manager/scripts [post]
func (h *scriptHandler) create(c *gin.Context) {
	// Acelasi POST primeste doua formate, dupa Content-Type : multipart/form-data
	// cu fisierul sau JSON doar cu datele, pentru un fisier aflat deja pe server.
	switch httpx.MediaType(c) {
	case "multipart/form-data":
		h.upload(c)
		return
	case "application/json":
	default:
		c.Header("Accept", "application/json, multipart/form-data")
		httpx.AbortWithProblem(c, http.StatusUnsupportedMediaType,
			"Corpul cererii trebuie trimis ca application/json sau multipart/form-data.")
		return
	}

	var req dto.ScriptRequest
	if !httpx.DecodeJSON(c, &req) {
		return
	}
	script, err := h.repo.Create(c.Request.Context(), req.ToModel())
	if err != nil {
		abortError(c, err)
		return
	}
	links := itemLinks(scriptsPath, script.ID, auth.FromContext(c))
	c.Header("Location", links["self"].Href)
	c.JSON(http.StatusCreated, dto.NewScript(script, links))
}

// replace: PUT /scripts/:id -> inlocuire completa (RFC 9110, 9.3.4).
// 204 daca scriptul exista (L3 1.2), 201 + reprezentarea daca PUT l-a creat.
//
// @Summary Inlocuieste un script; il creeaza daca nu exista
// @Security bearerAuth[admin]
// @Accept json
// @Param id path string true "Id-ul scriptului (ObjectID, 24 de caractere hexazecimale)" minlength(24) maxlength(24)
// @Param request body dto.ScriptRequest true "Scriptul; is_active este optional (implicit false)"
// @Produce application/problem+json
// @Failure 400 {object} httpx.Problem "Id-ul nu este valid, corpul lipseste sau nu este JSON valid"
// @Failure 401 {object} httpx.Problem "Token-ul lipseste sau nu este valid"
// @Header 401 {string} WWW-Authenticate "Bearer"
// @Failure 403 {object} httpx.Problem "Doar administratorul are acces"
// @Failure 413 {object} httpx.Problem "Corpul cererii depaseste 1 MiB"
// @Failure 415 {object} httpx.Problem "Corpul cererii nu este JSON"
// @Header 415 {string} Accept "application/json"
// @Failure 422 {object} httpx.Problem "Campuri lipsa, necunoscute sau cu valori nepermise"
// @Failure default {object} httpx.Problem "Eroare interna (500) sau serviciu indisponibil (503)"
// @Produce json
// @Success 201 {object} dto.Script "Scriptul a fost creat"
// @Success 204 "Scriptul a fost inlocuit"
// @Router /api/manager/scripts/{id} [put]
func (h *scriptHandler) replace(c *gin.Context) {
	id, ok := httpx.ParseID(c, "id")
	if !ok {
		return
	}
	var req dto.ScriptRequest
	if !httpx.DecodeJSON(c, &req) {
		return
	}
	script := req.ToModel()
	script.ID = id // la PUT id-ul vine din adresa, nu din corp
	created, err := h.repo.Replace(c.Request.Context(), script)
	if err != nil {
		abortError(c, err)
		return
	}
	if !created {
		c.Status(http.StatusNoContent)
		return
	}
	c.JSON(http.StatusCreated, dto.NewScript(script, itemLinks(scriptsPath, script.ID, auth.FromContext(c))))
}

// delete: DELETE /scripts/:id -> 200 cu ultima reprezentare
// Scriptul e scos si de pe calculatoarele pe care era instalat (stergere in cascada).
//
// @Summary Sterge un script, inclusiv de pe calculatoarele pe care este instalat
// @Security bearerAuth[admin]
// @Param id path string true "Id-ul scriptului (ObjectID, 24 de caractere hexazecimale)" minlength(24) maxlength(24)
// @Produce application/problem+json
// @Failure 400 {object} httpx.Problem "Id-ul din adresa nu este valid"
// @Failure 401 {object} httpx.Problem "Token-ul lipseste sau nu este valid"
// @Header 401 {string} WWW-Authenticate "Bearer"
// @Failure 403 {object} httpx.Problem "Doar administratorul are acces"
// @Failure 404 {object} httpx.Problem "Scriptul nu exista"
// @Failure default {object} httpx.Problem "Eroare interna (500) sau serviciu indisponibil (503)"
// @Produce json
// @Success 200 {object} dto.Script "Ultima reprezentare a scriptului"
// @Router /api/manager/scripts/{id} [delete]
func (h *scriptHandler) delete(c *gin.Context) {
	id, ok := httpx.ParseID(c, "id")
	if !ok {
		return
	}
	script, err := h.svc.DeleteScript(c.Request.Context(), id)
	if err != nil {
		abortError(c, err)
		return
	}
	if err := h.files.Remove(script.StorePath); err != nil {
		log.Printf("stergerea fisierului %s: %v", script.StorePath, err)
	}
	c.JSON(http.StatusOK, dto.NewScript(script, deletedLinks(scriptsPath)))
}
