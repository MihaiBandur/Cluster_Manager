package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"

	"job-management-service/internal/auth"
	"job-management-service/internal/dto"
	"job-management-service/internal/httpx"
	"job-management-service/internal/model"
)

// Rutele de legatura (L3 2.1, saptamana 3; SP 1.3). Pentru fiecare legatura:
//   GET    /a/{id}/b          lista, paginata
//   GET    /a/{id}/b/{idB}    un element din lista; 404 daca nu e legat
//   PUT    /a/{id}/b/{idB}    creeaza legatura: 201 daca e noua, 204 daca exista deja (idempotent)
//   DELETE /a/{id}/b/{idB}    desface legatura: 204; resursele raman (doar legatura dispare)
//
// PUT nu are corp: adresa spune tot ce trebuie legat de ce.

// ---------- scripturile unui calculator: /computers/:id/scripts ----------

func computerScriptsPath(c *gin.Context) string {
	return computersPath + "/" + c.Param("id") + "/scripts"
}

// listScripts: GET /computers/:id/scripts[?isActive=true|false][&verbose] (L3 2.1).
// Fara verbose, fiecare script apare doar cu id-ul si link-urile; cu verbose apar si numele
// si caile de stocare.
func (h *computerHandler) listScripts(c *gin.Context) {
	id, ok := httpx.ParseID(c, "id")
	if !ok {
		return
	}
	isActive, ok := httpx.QueryBool(c, "isActive")
	if !ok {
		return
	}
	verbose, ok := httpx.QueryFlag(c, "verbose")
	if !ok {
		return
	}
	page, ok := httpx.ParsePage(c)
	if !ok {
		return
	}
	identity := auth.FromContext(c)
	scripts, total, err := h.svc.ComputerScripts(c.Request.Context(), identity, id, isActive, page.Offset(), page.Size)
	if err != nil {
		abortError(c, err)
		return
	}
	clusterHref, ok := h.clusterHref(c, id)
	if !ok {
		return
	}

	items := scriptItems(scripts, computerScriptsPath(c), verbose, identity, clusterHref != "")
	body := httpx.NewCollection(items, page, total, c.Request.URL)
	addSubCollectionLinks(body.Links, computersPath+"/"+id.Hex(), computerScriptsPath(c), "scriptId", identity)
	if clusterHref != "" {
		delete(body.Links, "add")
		if identity.IsAdmin() {
			body.Links["cluster"] = httpx.Link{Href: clusterHref}
		}
	}
	c.JSON(http.StatusOK, body)
}

// clusterHref intoarce adresa clusterului din care face parte calculatorul ("" daca nu e in niciunul).
// Scripturile unui calculator din cluster se schimba doar prin cluster (SP 1.2), asa ca adminul nu
// primeste aici actiunile add/delete (ar da 409), ci link-ul "cluster", unde le gaseste (HATEOAS).
func (h *computerHandler) clusterHref(c *gin.Context, computerID bson.ObjectID) (string, bool) {
	cluster, inCluster, err := h.svc.ClusterOfComputer(c.Request.Context(), computerID)
	if err != nil {
		abortError(c, err)
		return "", false
	}
	if !inCluster {
		return "", true
	}
	return clustersPath + "/" + cluster.ID.Hex(), true
}

// scriptItems: elementele unei liste de scripturi instalate (pe un calculator sau pe un cluster).
// Fara verbose, fiecare script apare doar cu id-ul si link-urile. locked: fara actiunea delete.
func scriptItems(scripts []model.Script, subPath string, verbose bool, identity auth.Identity, locked bool) []any {
	items := make([]any, 0, len(scripts))
	for _, script := range scripts {
		links := installedScriptLinks(subPath, script.ID, identity)
		if locked {
			delete(links, "delete")
		}
		if verbose {
			items = append(items, dto.NewScript(script, links))
		} else {
			items = append(items, dto.Ref{ID: script.ID.Hex(), Links: links})
		}
	}
	return items
}

func (h *computerHandler) getScript(c *gin.Context) {
	id, ok := httpx.ParseID(c, "id")
	if !ok {
		return
	}
	scriptID, ok := httpx.ParseID(c, "scriptId")
	if !ok {
		return
	}
	identity := auth.FromContext(c)
	script, err := h.svc.ComputerScript(c.Request.Context(), identity, id, scriptID)
	if err != nil {
		abortError(c, err)
		return
	}
	clusterHref, ok := h.clusterHref(c, id)
	if !ok {
		return
	}
	links := installedScriptLinks(computerScriptsPath(c), scriptID, identity)
	if clusterHref != "" {
		delete(links, "delete")
	}
	c.JSON(http.StatusOK, dto.NewScript(script, links))
}

// installedScriptLinks: link-urile unui script instalat pe un calculator. Maintainerul primeste
// in plus actiunea "run" (POST), care porneste rularea scriptului (SP 1.3).
func installedScriptLinks(subPath string, scriptID bson.ObjectID, identity auth.Identity) httpx.Links {
	links := relationLinks(subPath, scriptID, "script", scriptsPath, identity)
	if identity.IsMaintainer() {
		links["run"] = httpx.Link{Href: links["self"].Href + "/tasks", Type: http.MethodPost}
	}
	return links
}

// installScript: PUT /computers/:id/scripts/:scriptId (SP 1.3: "instaleaza un script").
func (h *computerHandler) installScript(c *gin.Context) {
	id, ok := httpx.ParseID(c, "id")
	if !ok {
		return
	}
	scriptID, ok := httpx.ParseID(c, "scriptId")
	if !ok {
		return
	}
	created, err := h.svc.InstallScript(c.Request.Context(), id, scriptID)
	if err != nil {
		abortError(c, err)
		return
	}
	if !created {
		c.Status(http.StatusNoContent)
		return
	}
	// 201: intoarcem scriptul, vazut de pe calculator.
	identity := auth.FromContext(c)
	script, err := h.svc.ComputerScript(c.Request.Context(), identity, id, scriptID)
	if err != nil {
		abortError(c, err)
		return
	}
	c.JSON(http.StatusCreated, dto.NewScript(script, relationLinks(computerScriptsPath(c), scriptID, "script", scriptsPath, identity)))
}

// uninstallScript: DELETE /computers/:id/scripts/:scriptId (SP 1.3: "revoca un script").
func (h *computerHandler) uninstallScript(c *gin.Context) {
	id, ok := httpx.ParseID(c, "id")
	if !ok {
		return
	}
	scriptID, ok := httpx.ParseID(c, "scriptId")
	if !ok {
		return
	}
	if err := h.svc.UninstallScript(c.Request.Context(), id, scriptID); err != nil {
		abortError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// ---------- scripturile unui cluster: /clusters/:id/scripts ----------
// Configuratia comuna a calculatoarelor din cluster (SP 1.2). PUT si DELETE se aplica tuturor
// calculatoarelor lui, intr-o tranzactie; maintainerul primeste "run" pentru lansarea pe cluster.

func clusterScriptsPath(c *gin.Context) string {
	return clustersPath + "/" + c.Param("id") + "/scripts"
}

// listScripts: GET /clusters/:id/scripts[?isActive=true|false][&verbose], ca la calculatoare.
func (h *clusterHandler) listScripts(c *gin.Context) {
	id, ok := httpx.ParseID(c, "id")
	if !ok {
		return
	}
	isActive, ok := httpx.QueryBool(c, "isActive")
	if !ok {
		return
	}
	verbose, ok := httpx.QueryFlag(c, "verbose")
	if !ok {
		return
	}
	page, ok := httpx.ParsePage(c)
	if !ok {
		return
	}
	identity := auth.FromContext(c)
	scripts, total, err := h.svc.ClusterScripts(c.Request.Context(), identity, id, isActive, page.Offset(), page.Size)
	if err != nil {
		abortError(c, err)
		return
	}
	body := httpx.NewCollection(scriptItems(scripts, clusterScriptsPath(c), verbose, identity, false), page, total, c.Request.URL)
	addSubCollectionLinks(body.Links, clustersPath+"/"+id.Hex(), clusterScriptsPath(c), "scriptId", identity)
	c.JSON(http.StatusOK, body)
}

func (h *clusterHandler) getScript(c *gin.Context) {
	id, ok := httpx.ParseID(c, "id")
	if !ok {
		return
	}
	scriptID, ok := httpx.ParseID(c, "scriptId")
	if !ok {
		return
	}
	identity := auth.FromContext(c)
	script, err := h.svc.ClusterScript(c.Request.Context(), identity, id, scriptID)
	if err != nil {
		abortError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.NewScript(script, installedScriptLinks(clusterScriptsPath(c), scriptID, identity)))
}

// installScript: PUT /clusters/:id/scripts/:scriptId -> 201 sau 204; 409 daca clusterul e gol.
func (h *clusterHandler) installScript(c *gin.Context) {
	id, ok := httpx.ParseID(c, "id")
	if !ok {
		return
	}
	scriptID, ok := httpx.ParseID(c, "scriptId")
	if !ok {
		return
	}
	created, err := h.svc.InstallScriptOnCluster(c.Request.Context(), id, scriptID)
	if err != nil {
		abortError(c, err)
		return
	}
	if !created {
		c.Status(http.StatusNoContent)
		return
	}
	identity := auth.FromContext(c)
	script, err := h.svc.ClusterScript(c.Request.Context(), identity, id, scriptID)
	if err != nil {
		abortError(c, err)
		return
	}
	c.JSON(http.StatusCreated, dto.NewScript(script, relationLinks(clusterScriptsPath(c), scriptID, "script", scriptsPath, identity)))
}

// uninstallScript: DELETE /clusters/:id/scripts/:scriptId -> 204 (revocare de pe tot clusterul).
func (h *clusterHandler) uninstallScript(c *gin.Context) {
	id, ok := httpx.ParseID(c, "id")
	if !ok {
		return
	}
	scriptID, ok := httpx.ParseID(c, "scriptId")
	if !ok {
		return
	}
	if err := h.svc.UninstallScriptFromCluster(c.Request.Context(), id, scriptID); err != nil {
		abortError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// ---------- calculatoarele unui cluster: /clusters/:id/computers ----------

func clusterComputersPath(c *gin.Context) string {
	return clustersPath + "/" + c.Param("id") + "/computers"
}

func (h *clusterHandler) listComputers(c *gin.Context) {
	id, ok := httpx.ParseID(c, "id")
	if !ok {
		return
	}
	page, ok := httpx.ParsePage(c)
	if !ok {
		return
	}
	identity := auth.FromContext(c)
	computers, total, err := h.svc.ClusterComputers(c.Request.Context(), identity, id, page.Offset(), page.Size)
	if err != nil {
		abortError(c, err)
		return
	}

	subPath := clusterComputersPath(c)
	items := make([]dto.Computer, 0, len(computers))
	for _, computer := range computers {
		items = append(items, dto.NewComputer(computer, relationLinks(subPath, computer.ID, "computer", computersPath, identity)))
	}
	body := httpx.NewCollection(items, page, total, c.Request.URL)
	addSubCollectionLinks(body.Links, clustersPath+"/"+id.Hex(), subPath, "computerId", identity)
	c.JSON(http.StatusOK, body)
}

func (h *clusterHandler) getComputer(c *gin.Context) {
	id, ok := httpx.ParseID(c, "id")
	if !ok {
		return
	}
	computerID, ok := httpx.ParseID(c, "computerId")
	if !ok {
		return
	}
	identity := auth.FromContext(c)
	computer, err := h.svc.ClusterComputer(c.Request.Context(), identity, id, computerID)
	if err != nil {
		abortError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.NewComputer(computer, relationLinks(clusterComputersPath(c), computerID, "computer", computersPath, identity)))
}

// addComputer: PUT /clusters/:id/computers/:computerId (SP 1.3: "adauga un calculator in cluster").
// 409 daca acel calculator e deja in alt cluster sau are alte scripturi decat cele din cluster (SP 1.2).
func (h *clusterHandler) addComputer(c *gin.Context) {
	id, ok := httpx.ParseID(c, "id")
	if !ok {
		return
	}
	computerID, ok := httpx.ParseID(c, "computerId")
	if !ok {
		return
	}
	created, err := h.svc.AddComputerToCluster(c.Request.Context(), id, computerID)
	if err != nil {
		abortError(c, err)
		return
	}
	if !created {
		c.Status(http.StatusNoContent)
		return
	}
	identity := auth.FromContext(c)
	computer, err := h.svc.ClusterComputer(c.Request.Context(), identity, id, computerID)
	if err != nil {
		abortError(c, err)
		return
	}
	c.JSON(http.StatusCreated, dto.NewComputer(computer, relationLinks(clusterComputersPath(c), computerID, "computer", computersPath, identity)))
}

// removeComputer: DELETE /clusters/:id/computers/:computerId (SP 1.3: "elimina un calculator din cluster").
func (h *clusterHandler) removeComputer(c *gin.Context) {
	id, ok := httpx.ParseID(c, "id")
	if !ok {
		return
	}
	computerID, ok := httpx.ParseID(c, "computerId")
	if !ok {
		return
	}
	if err := h.svc.RemoveComputerFromCluster(c.Request.Context(), id, computerID); err != nil {
		abortError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
