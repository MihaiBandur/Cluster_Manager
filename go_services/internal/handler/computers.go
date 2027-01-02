package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"job-management-service/internal/auth"
	"job-management-service/internal/dto"
	"job-management-service/internal/httpx"
	"job-management-service/internal/repository"
	"job-management-service/internal/service"
)

const computersPath = basePath + "/computers"

// computerHandler este controller-ul pentru /computers si sub-colectiile lui (L3 2.1, SP 1.3).
type computerHandler struct {
	repo repository.ComputerRepository
	svc  *service.Service
}

// list: adminul vede toate calculatoarele; maintainerul doar pe cele repartizate lui (L3 2.1).
//
// @Summary Lista calculatoarelor; maintainerul le vede doar pe cele repartizate lui
// @Security bearerAuth
// @Param page query int false "Numarul paginii" minimum(1) maximum(2147483647) default(1)
// @Param items_per_page query int false "Numarul de elemente pe pagina" minimum(1) maximum(100) default(10)
// @Produce application/problem+json
// @Failure 400 {object} httpx.Problem "Parametrii de paginare nu sunt valizi"
// @Failure 401 {object} httpx.Problem "Token-ul lipseste sau nu este valid"
// @Header 401 {string} WWW-Authenticate "Bearer"
// @Failure default {object} httpx.Problem "Eroare interna (500) sau serviciu indisponibil (503)"
// @Produce json
// @Success 200 {object} httpx.Collection[dto.Computer] "O pagina de calculatoare"
// @Router /api/manager/computers [get]
func (h *computerHandler) list(c *gin.Context) {
	page, ok := httpx.ParsePage(c)
	if !ok {
		return
	}
	identity := auth.FromContext(c)
	computers, total, err := h.svc.ListComputers(c.Request.Context(), identity, page.Offset(), page.Size)
	if err != nil {
		abortError(c, err)
		return
	}

	items := make([]dto.Computer, 0, len(computers))
	for _, computer := range computers {
		items = append(items, dto.NewComputer(computer, computerLinks(computer.ID, identity)))
	}
	body := httpx.NewCollection(items, page, total, c.Request.URL)
	addCollectionLinks(body.Links, computersPath, identity)
	c.JSON(http.StatusOK, body)
}

// get: 200; 404 daca nu exista; 403 daca maintainerul nu il are asignat.
//
// @Summary Un calculator
// @Security bearerAuth
// @Param id path string true "Id-ul calculatorului (ObjectID, 24 de caractere hexazecimale)" minlength(24) maxlength(24)
// @Produce application/problem+json
// @Failure 400 {object} httpx.Problem "Id-ul din adresa nu este valid"
// @Failure 401 {object} httpx.Problem "Token-ul lipseste sau nu este valid"
// @Header 401 {string} WWW-Authenticate "Bearer"
// @Failure 403 {object} httpx.Problem "Calculatorul nu este repartizat acestui maintainer"
// @Failure 404 {object} httpx.Problem "Calculatorul nu exista"
// @Failure default {object} httpx.Problem "Eroare interna (500) sau serviciu indisponibil (503)"
// @Produce json
// @Success 200 {object} dto.Computer "Calculatorul"
// @Router /api/manager/computers/{id} [get]
func (h *computerHandler) get(c *gin.Context) {
	id, ok := httpx.ParseID(c, "id")
	if !ok {
		return
	}
	identity := auth.FromContext(c)
	computer, err := h.svc.GetComputer(c.Request.Context(), identity, id)
	if err != nil {
		abortError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.NewComputer(computer, computerLinks(computer.ID, identity)))
}

// create: POST /computers -> 201 + Location; 409 daca IP-ul sau hostname-ul exista deja.
//
// @Summary Adauga un calculator
// @Security bearerAuth[admin]
// @Accept json
// @Param request body dto.ComputerRequest true "Calculatorul; hostname este optional"
// @Produce application/problem+json
// @Failure 400 {object} httpx.Problem "Corpul cererii lipseste sau nu este JSON valid"
// @Failure 401 {object} httpx.Problem "Token-ul lipseste sau nu este valid"
// @Header 401 {string} WWW-Authenticate "Bearer"
// @Failure 403 {object} httpx.Problem "Doar administratorul are acces"
// @Failure 409 {object} httpx.Problem "IP-ul sau hostname-ul apartine altui calculator"
// @Failure 413 {object} httpx.Problem "Corpul cererii depaseste 1 MiB"
// @Failure 415 {object} httpx.Problem "Corpul cererii nu este JSON"
// @Header 415 {string} Accept "application/json"
// @Failure 422 {object} httpx.Problem "Campuri lipsa, necunoscute sau cu valori nepermise"
// @Failure default {object} httpx.Problem "Eroare interna (500) sau serviciu indisponibil (503)"
// @Produce json
// @Success 201 {object} dto.Computer "Calculatorul adaugat"
// @Header 201 {string} Location "Adresa calculatorului"
// @Router /api/manager/computers [post]
func (h *computerHandler) create(c *gin.Context) {
	var req dto.ComputerRequest
	if !httpx.DecodeJSON(c, &req) {
		return
	}
	computer, err := h.repo.Create(c.Request.Context(), req.ToModel())
	if err != nil {
		abortError(c, err)
		return
	}
	links := computerLinks(computer.ID, auth.FromContext(c))
	c.Header("Location", links["self"].Href)
	c.JSON(http.StatusCreated, dto.NewComputer(computer, links))
}

// replace: PUT /computers/:id -> 204 sau 201. Inlocuieste IP-ul si hostname-ul (un hostname
// omis se sterge); scripturile si maintainerii asignati raman.
//
// @Summary Inlocuieste IP-ul si hostname-ul unui calculator; il creeaza daca nu exista
// @Security bearerAuth[admin]
// @Accept json
// @Param id path string true "Id-ul calculatorului (ObjectID, 24 de caractere hexazecimale)" minlength(24) maxlength(24)
// @Param request body dto.ComputerRequest true "Calculatorul; un hostname omis se sterge"
// @Produce application/problem+json
// @Failure 400 {object} httpx.Problem "Id-ul nu este valid, corpul lipseste sau nu este JSON valid"
// @Failure 401 {object} httpx.Problem "Token-ul lipseste sau nu este valid"
// @Header 401 {string} WWW-Authenticate "Bearer"
// @Failure 403 {object} httpx.Problem "Doar administratorul are acces"
// @Failure 409 {object} httpx.Problem "IP-ul sau hostname-ul apartine altui calculator"
// @Failure 413 {object} httpx.Problem "Corpul cererii depaseste 1 MiB"
// @Failure 415 {object} httpx.Problem "Corpul cererii nu este JSON"
// @Header 415 {string} Accept "application/json"
// @Failure 422 {object} httpx.Problem "Campuri lipsa, necunoscute sau cu valori nepermise"
// @Failure default {object} httpx.Problem "Eroare interna (500) sau serviciu indisponibil (503)"
// @Produce json
// @Success 201 {object} dto.Computer "Calculatorul a fost creat"
// @Success 204 "Calculatorul a fost inlocuit"
// @Router /api/manager/computers/{id} [put]
func (h *computerHandler) replace(c *gin.Context) {
	id, ok := httpx.ParseID(c, "id")
	if !ok {
		return
	}
	var req dto.ComputerRequest
	if !httpx.DecodeJSON(c, &req) {
		return
	}
	computer := req.ToModel()
	computer.ID = id
	created, err := h.repo.Replace(c.Request.Context(), computer)
	if err != nil {
		abortError(c, err)
		return
	}
	if !created {
		c.Status(http.StatusNoContent)
		return
	}
	c.JSON(http.StatusCreated, dto.NewComputer(computer, computerLinks(computer.ID, auth.FromContext(c))))
}

// delete: 200 cu ultima reprezentare; calculatorul dispare si din clustere si de la maintaineri.
//
// @Summary Sterge un calculator, inclusiv din clustere si de la maintaineri
// @Security bearerAuth[admin]
// @Param id path string true "Id-ul calculatorului (ObjectID, 24 de caractere hexazecimale)" minlength(24) maxlength(24)
// @Produce application/problem+json
// @Failure 400 {object} httpx.Problem "Id-ul din adresa nu este valid"
// @Failure 401 {object} httpx.Problem "Token-ul lipseste sau nu este valid"
// @Header 401 {string} WWW-Authenticate "Bearer"
// @Failure 403 {object} httpx.Problem "Doar administratorul are acces"
// @Failure 404 {object} httpx.Problem "Calculatorul nu exista"
// @Failure default {object} httpx.Problem "Eroare interna (500) sau serviciu indisponibil (503)"
// @Produce json
// @Success 200 {object} dto.Computer "Ultima reprezentare a calculatorului"
// @Router /api/manager/computers/{id} [delete]
func (h *computerHandler) delete(c *gin.Context) {
	id, ok := httpx.ParseID(c, "id")
	if !ok {
		return
	}
	computer, err := h.svc.DeleteComputer(c.Request.Context(), id)
	if err != nil {
		abortError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.NewComputer(computer, deletedLinks(computersPath)))
}
