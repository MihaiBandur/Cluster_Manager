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

// ---------- scripturile unui calculator: /computers/:id/scripts ----------

func computerScriptsPath(c *gin.Context) string {
	return computersPath + "/" + c.Param("id") + "/scripts"
}

// listScripts: GET /computers/:id/scripts[?isActive=true|false][&verbose]
// Fara verbose, fiecare script apare doar cu id-ul si link-urile; cu verbose apar si numele
// si caile de stocare.
//
// @Summary Scripturile instalate pe un calculator
// @Security bearerAuth
// @Param id path string true "Id-ul calculatorului (ObjectID, 24 de caractere hexazecimale)" minlength(24) maxlength(24)
// @Param is_active query bool false "Doar scripturile active (true) sau doar cele inactive (false)"
// @Param verbose query bool false "Cu ?verbose sau ?verbose=true, fiecare script apare complet; altfel doar id si _links"
// @Param page query int false "Numarul paginii" minimum(1) maximum(2147483647) default(1)
// @Param items_per_page query int false "Numarul de elemente pe pagina" minimum(1) maximum(100) default(10)
// @Produce application/problem+json
// @Failure 400 {object} httpx.Problem "Id-ul sau parametrii din adresa nu sunt valizi"
// @Failure 401 {object} httpx.Problem "Token-ul lipseste sau nu este valid"
// @Header 401 {string} WWW-Authenticate "Bearer"
// @Failure 403 {object} httpx.Problem "Calculatorul nu este repartizat acestui maintainer"
// @Failure 404 {object} httpx.Problem "Calculatorul nu exista"
// @Failure default {object} httpx.Problem "Eroare interna (500) sau serviciu indisponibil (503)"
// @Produce json
// @Success 200 {object} httpx.Collection[dto.Ref] "O pagina de scripturi; cu verbose, fiecare element are toate campurile din dto.Script"
// @Router /api/manager/computers/{id}/scripts [get]
func (h *computerHandler) listScripts(c *gin.Context) {
	id, ok := httpx.ParseID(c, "id")
	if !ok {
		return
	}
	isActive, ok := httpx.QueryBool(c, "is_active")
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

// @Summary Un script instalat pe un calculator
// @Security bearerAuth
// @Param id path string true "Id-ul calculatorului (ObjectID, 24 de caractere hexazecimale)" minlength(24) maxlength(24)
// @Param scriptId path string true "Id-ul scriptului (ObjectID, 24 de caractere hexazecimale)" minlength(24) maxlength(24)
// @Produce application/problem+json
// @Failure 400 {object} httpx.Problem "Un id din adresa nu este valid"
// @Failure 401 {object} httpx.Problem "Token-ul lipseste sau nu este valid"
// @Header 401 {string} WWW-Authenticate "Bearer"
// @Failure 403 {object} httpx.Problem "Calculatorul nu este repartizat acestui maintainer"
// @Failure 404 {object} httpx.Problem "Calculatorul nu exista sau nu are scriptul instalat"
// @Failure default {object} httpx.Problem "Eroare interna (500) sau serviciu indisponibil (503)"
// @Produce json
// @Success 200 {object} dto.Script "Scriptul"
// @Router /api/manager/computers/{id}/scripts/{scriptId} [get]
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
// in plus actiunea "run" (POST), care porneste rularea scriptului
func installedScriptLinks(subPath string, scriptID bson.ObjectID, identity auth.Identity) httpx.Links {
	links := relationLinks(subPath, scriptID, "script", scriptsPath, identity)
	if identity.IsMaintainer() {
		links["run"] = httpx.Link{Href: links["self"].Href + "/tasks", Type: http.MethodPost}
	}
	return links
}

// installScript: PUT /computers/:id/scripts/:scriptId se instaleaza un script
//
// @Summary Instaleaza un script pe un calculator
// @Security bearerAuth[admin]
// @Param id path string true "Id-ul calculatorului (ObjectID, 24 de caractere hexazecimale)" minlength(24) maxlength(24)
// @Param scriptId path string true "Id-ul scriptului (ObjectID, 24 de caractere hexazecimale)" minlength(24) maxlength(24)
// @Produce application/problem+json
// @Failure 400 {object} httpx.Problem "Un id din adresa nu este valid"
// @Failure 401 {object} httpx.Problem "Token-ul lipseste sau nu este valid"
// @Header 401 {string} WWW-Authenticate "Bearer"
// @Failure 403 {object} httpx.Problem "Doar administratorul are acces"
// @Failure 404 {object} httpx.Problem "Calculatorul sau scriptul nu exista"
// @Failure 409 {object} httpx.Problem "Calculatorul face parte dintr-un cluster: scriptul se instaleaza pe cluster"
// @Failure default {object} httpx.Problem "Eroare interna (500) sau serviciu indisponibil (503)"
// @Produce json
// @Success 201 {object} dto.Script "Scriptul a fost instalat"
// @Success 204 "Scriptul era deja instalat"
// @Router /api/manager/computers/{id}/scripts/{scriptId} [put]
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

	identity := auth.FromContext(c)
	script, err := h.svc.ComputerScript(c.Request.Context(), identity, id, scriptID)
	if err != nil {
		abortError(c, err)
		return
	}
	c.JSON(http.StatusCreated, dto.NewScript(script, relationLinks(computerScriptsPath(c), scriptID, "script", scriptsPath, identity)))
}

// uninstallScript: DELETE /computers/:id/scripts/:scriptId
//
// @Summary Revoca un script de pe un calculator
// @Security bearerAuth[admin]
// @Param id path string true "Id-ul calculatorului (ObjectID, 24 de caractere hexazecimale)" minlength(24) maxlength(24)
// @Param scriptId path string true "Id-ul scriptului (ObjectID, 24 de caractere hexazecimale)" minlength(24) maxlength(24)
// @Produce application/problem+json
// @Failure 400 {object} httpx.Problem "Un id din adresa nu este valid"
// @Failure 401 {object} httpx.Problem "Token-ul lipseste sau nu este valid"
// @Header 401 {string} WWW-Authenticate "Bearer"
// @Failure 403 {object} httpx.Problem "Doar administratorul are acces"
// @Failure 404 {object} httpx.Problem "Calculatorul nu exista sau nu are scriptul instalat"
// @Failure 409 {object} httpx.Problem "Calculatorul face parte dintr-un cluster: scriptul se revoca de pe cluster"
// @Failure default {object} httpx.Problem "Eroare interna (500) sau serviciu indisponibil (503)"
// @Success 204 "Scriptul a fost revocat"
// @Router /api/manager/computers/{id}/scripts/{scriptId} [delete]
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

// scripturile unui cluster: /clusters/:id/scripts
// configuratia comuna a calculatoarelor din cluster PUT si DELETE se aplica tuturor
// calculatoarelor lui, intr-o tranzactie maintainerul primeste run pentru lansarea pe cluster.

func clusterScriptsPath(c *gin.Context) string {
	return clustersPath + "/" + c.Param("id") + "/scripts"
}

// listScripts: GET /clusters/:id/scripts[?isActive=true|false][&verbose], ca la calculatoare.
//
// @Summary Scripturile instalate pe un cluster
// @Security bearerAuth
// @Param id path string true "Id-ul clusterului (ObjectID, 24 de caractere hexazecimale)" minlength(24) maxlength(24)
// @Param is_active query bool false "Doar scripturile active (true) sau doar cele inactive (false)"
// @Param verbose query bool false "Cu ?verbose sau ?verbose=true, fiecare script apare complet; altfel doar id si _links"
// @Param page query int false "Numarul paginii" minimum(1) maximum(2147483647) default(1)
// @Param items_per_page query int false "Numarul de elemente pe pagina" minimum(1) maximum(100) default(10)
// @Produce application/problem+json
// @Failure 400 {object} httpx.Problem "Id-ul sau parametrii din adresa nu sunt valizi"
// @Failure 401 {object} httpx.Problem "Token-ul lipseste sau nu este valid"
// @Header 401 {string} WWW-Authenticate "Bearer"
// @Failure 403 {object} httpx.Problem "Clusterul nu este repartizat acestui maintainer"
// @Failure 404 {object} httpx.Problem "Clusterul nu exista"
// @Failure default {object} httpx.Problem "Eroare interna (500) sau serviciu indisponibil (503)"
// @Produce json
// @Success 200 {object} httpx.Collection[dto.Ref] "O pagina de scripturi; cu verbose, fiecare element are toate campurile din dto.Script"
// @Router /api/manager/clusters/{id}/scripts [get]
func (h *clusterHandler) listScripts(c *gin.Context) {
	id, ok := httpx.ParseID(c, "id")
	if !ok {
		return
	}
	isActive, ok := httpx.QueryBool(c, "is_active")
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

// @Summary Un script instalat pe un cluster
// @Security bearerAuth
// @Param id path string true "Id-ul clusterului (ObjectID, 24 de caractere hexazecimale)" minlength(24) maxlength(24)
// @Param scriptId path string true "Id-ul scriptului (ObjectID, 24 de caractere hexazecimale)" minlength(24) maxlength(24)
// @Produce application/problem+json
// @Failure 400 {object} httpx.Problem "Un id din adresa nu este valid"
// @Failure 401 {object} httpx.Problem "Token-ul lipseste sau nu este valid"
// @Header 401 {string} WWW-Authenticate "Bearer"
// @Failure 403 {object} httpx.Problem "Clusterul nu este repartizat acestui maintainer"
// @Failure 404 {object} httpx.Problem "Clusterul nu exista sau nu are scriptul instalat"
// @Failure default {object} httpx.Problem "Eroare interna (500) sau serviciu indisponibil (503)"
// @Produce json
// @Success 200 {object} dto.Script "Scriptul"
// @Router /api/manager/clusters/{id}/scripts/{scriptId} [get]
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

// installScript PUT /clusters/:id/scripts/:scriptId -> 201 sau 204 sau  409 daca clusterul e gol.
//
// @Summary Instaleaza un script pe toate calculatoarele unui cluster
// @Security bearerAuth[admin]
// @Param id path string true "Id-ul clusterului (ObjectID, 24 de caractere hexazecimale)" minlength(24) maxlength(24)
// @Param scriptId path string true "Id-ul scriptului (ObjectID, 24 de caractere hexazecimale)" minlength(24) maxlength(24)
// @Produce application/problem+json
// @Failure 400 {object} httpx.Problem "Un id din adresa nu este valid"
// @Failure 401 {object} httpx.Problem "Token-ul lipseste sau nu este valid"
// @Header 401 {string} WWW-Authenticate "Bearer"
// @Failure 403 {object} httpx.Problem "Doar administratorul are acces"
// @Failure 404 {object} httpx.Problem "Clusterul sau scriptul nu exista"
// @Failure 409 {object} httpx.Problem "Clusterul nu are niciun calculator"
// @Failure default {object} httpx.Problem "Eroare interna (500) sau serviciu indisponibil (503)"
// @Produce json
// @Success 201 {object} dto.Script "Scriptul a fost instalat"
// @Success 204 "Scriptul era deja instalat"
// @Router /api/manager/clusters/{id}/scripts/{scriptId} [put]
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
//
// @Summary Revoca un script de pe toate calculatoarele unui cluster
// @Security bearerAuth[admin]
// @Param id path string true "Id-ul clusterului (ObjectID, 24 de caractere hexazecimale)" minlength(24) maxlength(24)
// @Param scriptId path string true "Id-ul scriptului (ObjectID, 24 de caractere hexazecimale)" minlength(24) maxlength(24)
// @Produce application/problem+json
// @Failure 400 {object} httpx.Problem "Un id din adresa nu este valid"
// @Failure 401 {object} httpx.Problem "Token-ul lipseste sau nu este valid"
// @Header 401 {string} WWW-Authenticate "Bearer"
// @Failure 403 {object} httpx.Problem "Doar administratorul are acces"
// @Failure 404 {object} httpx.Problem "Clusterul nu exista sau nu are scriptul instalat"
// @Failure default {object} httpx.Problem "Eroare interna (500) sau serviciu indisponibil (503)"
// @Success 204 "Scriptul a fost revocat"
// @Router /api/manager/clusters/{id}/scripts/{scriptId} [delete]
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

// @Summary Calculatoarele unui cluster
// @Security bearerAuth
// @Param id path string true "Id-ul clusterului (ObjectID, 24 de caractere hexazecimale)" minlength(24) maxlength(24)
// @Param page query int false "Numarul paginii" minimum(1) maximum(2147483647) default(1)
// @Param items_per_page query int false "Numarul de elemente pe pagina" minimum(1) maximum(100) default(10)
// @Produce application/problem+json
// @Failure 400 {object} httpx.Problem "Id-ul sau parametrii de paginare nu sunt valizi"
// @Failure 401 {object} httpx.Problem "Token-ul lipseste sau nu este valid"
// @Header 401 {string} WWW-Authenticate "Bearer"
// @Failure 403 {object} httpx.Problem "Clusterul nu este repartizat acestui maintainer"
// @Failure 404 {object} httpx.Problem "Clusterul nu exista"
// @Failure default {object} httpx.Problem "Eroare interna (500) sau serviciu indisponibil (503)"
// @Produce json
// @Success 200 {object} httpx.Collection[dto.Computer] "O pagina de calculatoare"
// @Router /api/manager/clusters/{id}/computers [get]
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

// @Summary Un calculator din cluster
// @Security bearerAuth
// @Param id path string true "Id-ul clusterului (ObjectID, 24 de caractere hexazecimale)" minlength(24) maxlength(24)
// @Param computerId path string true "Id-ul calculatorului (ObjectID, 24 de caractere hexazecimale)" minlength(24) maxlength(24)
// @Produce application/problem+json
// @Failure 400 {object} httpx.Problem "Un id din adresa nu este valid"
// @Failure 401 {object} httpx.Problem "Token-ul lipseste sau nu este valid"
// @Header 401 {string} WWW-Authenticate "Bearer"
// @Failure 403 {object} httpx.Problem "Clusterul nu este repartizat acestui maintainer"
// @Failure 404 {object} httpx.Problem "Clusterul nu exista sau nu contine calculatorul"
// @Failure default {object} httpx.Problem "Eroare interna (500) sau serviciu indisponibil (503)"
// @Produce json
// @Success 200 {object} dto.Computer "Calculatorul"
// @Router /api/manager/clusters/{id}/computers/{computerId} [get]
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
//
// @Summary Adauga un calculator intr-un cluster
// @Security bearerAuth[admin]
// @Param id path string true "Id-ul clusterului (ObjectID, 24 de caractere hexazecimale)" minlength(24) maxlength(24)
// @Param computerId path string true "Id-ul calculatorului (ObjectID, 24 de caractere hexazecimale)" minlength(24) maxlength(24)
// @Produce application/problem+json
// @Failure 400 {object} httpx.Problem "Un id din adresa nu este valid"
// @Failure 401 {object} httpx.Problem "Token-ul lipseste sau nu este valid"
// @Header 401 {string} WWW-Authenticate "Bearer"
// @Failure 403 {object} httpx.Problem "Doar administratorul are acces"
// @Failure 404 {object} httpx.Problem "Clusterul sau calculatorul nu exista"
// @Failure 409 {object} httpx.Problem "Calculatorul este in alt cluster sau nu are aceleasi scripturi ca acesta"
// @Failure default {object} httpx.Problem "Eroare interna (500) sau serviciu indisponibil (503)"
// @Produce json
// @Success 201 {object} dto.Computer "Calculatorul a fost adaugat in cluster"
// @Success 204 "Calculatorul era deja in cluster"
// @Router /api/manager/clusters/{id}/computers/{computerId} [put]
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
//
// @Summary Elimina un calculator dintr-un cluster
// @Security bearerAuth[admin]
// @Param id path string true "Id-ul clusterului (ObjectID, 24 de caractere hexazecimale)" minlength(24) maxlength(24)
// @Param computerId path string true "Id-ul calculatorului (ObjectID, 24 de caractere hexazecimale)" minlength(24) maxlength(24)
// @Produce application/problem+json
// @Failure 400 {object} httpx.Problem "Un id din adresa nu este valid"
// @Failure 401 {object} httpx.Problem "Token-ul lipseste sau nu este valid"
// @Header 401 {string} WWW-Authenticate "Bearer"
// @Failure 403 {object} httpx.Problem "Doar administratorul are acces"
// @Failure 404 {object} httpx.Problem "Clusterul nu exista sau nu contine calculatorul"
// @Failure default {object} httpx.Problem "Eroare interna (500) sau serviciu indisponibil (503)"
// @Success 204 "Calculatorul a fost eliminat din cluster"
// @Router /api/manager/clusters/{id}/computers/{computerId} [delete]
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
