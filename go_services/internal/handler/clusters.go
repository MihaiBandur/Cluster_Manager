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

const clustersPath = basePath + "/clusters"

// clusterHandler este controller-ul pentru /clusters si sub-colectiile lui
type clusterHandler struct {
	repo repository.ClusterRepository
	svc  *service.Service
}

// list: adminul vede toate clusterele; maintainerul doar pe cele repartizate lui
//
// @Summary Lista clusterelor; maintainerul le vede doar pe cele repartizate lui
// @Security bearerAuth
// @Param page query int false "Numarul paginii" minimum(1) maximum(2147483647) default(1)
// @Param items_per_page query int false "Numarul de elemente pe pagina" minimum(1) maximum(100) default(10)
// @Produce application/problem+json
// @Failure 400 {object} httpx.Problem "Parametrii de paginare nu sunt valizi"
// @Failure 401 {object} httpx.Problem "Token-ul lipseste sau nu este valid"
// @Header 401 {string} WWW-Authenticate "Bearer"
// @Failure default {object} httpx.Problem "Eroare interna (500) sau serviciu indisponibil (503)"
// @Produce json
// @Success 200 {object} httpx.Collection[dto.Cluster] "O pagina de clustere"
// @Router /api/manager/clusters [get]
func (h *clusterHandler) list(c *gin.Context) {
	page, ok := httpx.ParsePage(c)
	if !ok {
		return
	}
	identity := auth.FromContext(c)
	clusters, total, err := h.svc.ListClusters(c.Request.Context(), identity, page.Offset(), page.Size)
	if err != nil {
		abortError(c, err)
		return
	}

	items := make([]dto.Cluster, 0, len(clusters))
	for _, cluster := range clusters {
		items = append(items, dto.NewCluster(cluster, clusterLinks(cluster.ID, identity)))
	}
	body := httpx.NewCollection(items, page, total, c.Request.URL)
	addCollectionLinks(body.Links, clustersPath, identity)
	c.JSON(http.StatusOK, body)
}

// get: 200; 404 daca nu exista; 403 daca maintainerul nu il are asignat.
//
// @Summary Un cluster
// @Security bearerAuth
// @Param id path string true "Id-ul clusterului (ObjectID, 24 de caractere hexazecimale)" minlength(24) maxlength(24)
// @Produce application/problem+json
// @Failure 400 {object} httpx.Problem "Id-ul din adresa nu este valid"
// @Failure 401 {object} httpx.Problem "Token-ul lipseste sau nu este valid"
// @Header 401 {string} WWW-Authenticate "Bearer"
// @Failure 403 {object} httpx.Problem "Clusterul nu este repartizat acestui maintainer"
// @Failure 404 {object} httpx.Problem "Clusterul nu exista"
// @Failure default {object} httpx.Problem "Eroare interna (500) sau serviciu indisponibil (503)"
// @Produce json
// @Success 200 {object} dto.Cluster "Clusterul"
// @Router /api/manager/clusters/{id} [get]
func (h *clusterHandler) get(c *gin.Context) {
	id, ok := httpx.ParseID(c, "id")
	if !ok {
		return
	}
	identity := auth.FromContext(c)
	cluster, err := h.svc.GetCluster(c.Request.Context(), identity, id)
	if err != nil {
		abortError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.NewCluster(cluster, clusterLinks(cluster.ID, identity)))
}

// create: POST /clusters -> 201 + Location; 409 daca numele exista deja.
//
// @Summary Adauga un cluster
// @Security bearerAuth[admin]
// @Accept json
// @Param request body dto.ClusterRequest true "Clusterul"
// @Produce application/problem+json
// @Failure 400 {object} httpx.Problem "Corpul cererii lipseste sau nu este JSON valid"
// @Failure 401 {object} httpx.Problem "Token-ul lipseste sau nu este valid"
// @Header 401 {string} WWW-Authenticate "Bearer"
// @Failure 403 {object} httpx.Problem "Doar administratorul are acces"
// @Failure 409 {object} httpx.Problem "Numele apartine altui cluster"
// @Failure 413 {object} httpx.Problem "Corpul cererii depaseste 1 MiB"
// @Failure 415 {object} httpx.Problem "Corpul cererii nu este JSON"
// @Header 415 {string} Accept "application/json"
// @Failure 422 {object} httpx.Problem "Campuri lipsa, necunoscute sau cu valori nepermise"
// @Failure default {object} httpx.Problem "Eroare interna (500) sau serviciu indisponibil (503)"
// @Produce json
// @Success 201 {object} dto.Cluster "Clusterul adaugat"
// @Header 201 {string} Location "Adresa clusterului"
// @Router /api/manager/clusters [post]
func (h *clusterHandler) create(c *gin.Context) {
	var req dto.ClusterRequest
	if !httpx.DecodeJSON(c, &req) {
		return
	}
	cluster, err := h.repo.Create(c.Request.Context(), req.ToModel())
	if err != nil {
		abortError(c, err)
		return
	}
	links := clusterLinks(cluster.ID, auth.FromContext(c))
	c.Header("Location", links["self"].Href)
	c.JSON(http.StatusCreated, dto.NewCluster(cluster, links))
}

// replace: PUT /clusters/:id -> 204 sau 201. Inlocuieste numele; calculatoarele si
// maintainerii asignati raman.
//
// @Summary Inlocuieste numele unui cluster; il creeaza daca nu exista
// @Security bearerAuth[admin]
// @Accept json
// @Param id path string true "Id-ul clusterului (ObjectID, 24 de caractere hexazecimale)" minlength(24) maxlength(24)
// @Param request body dto.ClusterRequest true "Clusterul"
// @Produce application/problem+json
// @Failure 400 {object} httpx.Problem "Id-ul nu este valid, corpul lipseste sau nu este JSON valid"
// @Failure 401 {object} httpx.Problem "Token-ul lipseste sau nu este valid"
// @Header 401 {string} WWW-Authenticate "Bearer"
// @Failure 403 {object} httpx.Problem "Doar administratorul are acces"
// @Failure 409 {object} httpx.Problem "Numele apartine altui cluster"
// @Failure 413 {object} httpx.Problem "Corpul cererii depaseste 1 MiB"
// @Failure 415 {object} httpx.Problem "Corpul cererii nu este JSON"
// @Header 415 {string} Accept "application/json"
// @Failure 422 {object} httpx.Problem "Campuri lipsa, necunoscute sau cu valori nepermise"
// @Failure default {object} httpx.Problem "Eroare interna (500) sau serviciu indisponibil (503)"
// @Produce json
// @Success 201 {object} dto.Cluster "Clusterul a fost creat"
// @Success 204 "Clusterul a fost inlocuit"
// @Router /api/manager/clusters/{id} [put]
func (h *clusterHandler) replace(c *gin.Context) {
	id, ok := httpx.ParseID(c, "id")
	if !ok {
		return
	}
	var req dto.ClusterRequest
	if !httpx.DecodeJSON(c, &req) {
		return
	}
	cluster := req.ToModel()
	cluster.ID = id
	created, err := h.repo.Replace(c.Request.Context(), cluster)
	if err != nil {
		abortError(c, err)
		return
	}
	if !created {
		c.Status(http.StatusNoContent)
		return
	}
	c.JSON(http.StatusCreated, dto.NewCluster(cluster, clusterLinks(cluster.ID, auth.FromContext(c))))
}

// delete: 200 cu ultima reprezentare; clusterul dispare si din lista maintainerilor.
// Calculatoarele din el raman doar ca nu mai fac parte din niciun cluster.
//
// @Summary Sterge un cluster; calculatoarele din el raman
// @Security bearerAuth[admin]
// @Param id path string true "Id-ul clusterului (ObjectID, 24 de caractere hexazecimale)" minlength(24) maxlength(24)
// @Produce application/problem+json
// @Failure 400 {object} httpx.Problem "Id-ul din adresa nu este valid"
// @Failure 401 {object} httpx.Problem "Token-ul lipseste sau nu este valid"
// @Header 401 {string} WWW-Authenticate "Bearer"
// @Failure 403 {object} httpx.Problem "Doar administratorul are acces"
// @Failure 404 {object} httpx.Problem "Clusterul nu exista"
// @Failure default {object} httpx.Problem "Eroare interna (500) sau serviciu indisponibil (503)"
// @Produce json
// @Success 200 {object} dto.Cluster "Ultima reprezentare a clusterului"
// @Router /api/manager/clusters/{id} [delete]
func (h *clusterHandler) delete(c *gin.Context) {
	id, ok := httpx.ParseID(c, "id")
	if !ok {
		return
	}
	cluster, err := h.svc.DeleteCluster(c.Request.Context(), id)
	if err != nil {
		abortError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.NewCluster(cluster, deletedLinks(clustersPath)))
}
