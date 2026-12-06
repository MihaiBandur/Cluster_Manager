package handler

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"job-management-service/api"
)

// openAPIDocument citeste documentul exact cum il trimite serviciul.
func openAPIDocument(t *testing.T) []byte {
	t.Helper()
	document, err := api.JSON()
	if err != nil {
		t.Fatal(err)
	}
	return document
}

// routerWithoutDB construieste router-ul fara baza de date: ajunge pentru a lista rutele si
// pentru rutele care nu ating stocarea.
func routerWithoutDB(deps Dependencies) *gin.Engine {
	gin.SetMode(gin.TestMode)
	gin.DefaultWriter = io.Discard
	return NewRouter(deps)
}

// ginParam recunoaste parametrii din caile Gin (":id"); OpenAPI ii scrie "{id}".
var ginParam = regexp.MustCompile(`:(\w+)`)

// Fiecare ruta din router trebuie sa apara in document si invers, ca documentul sa nu
// ramana in urma codului. Testul nu are nevoie de baza de date: doar listeaza rutele.
func TestOpenAPICoversAllRoutes(t *testing.T) {
	var doc struct {
		Paths map[string]map[string]json.RawMessage `json:"paths"`
	}
	if err := json.Unmarshal(openAPIDocument(t), &doc); err != nil {
		t.Fatal(err)
	}

	documented := map[string]bool{}
	for path, item := range doc.Paths {
		for method := range item {
			switch method {
			case "$ref", "parameters", "summary", "description", "servers":
				continue // campuri comune caii, nu operatii
			}
			documented[strings.ToUpper(method)+" "+path] = true
		}
	}

	var missing []string
	for _, route := range routerWithoutDB(Dependencies{}).Routes() {
		key := route.Method + " " + ginParam.ReplaceAllString(route.Path, "{$1}")
		if documented[key] {
			delete(documented, key)
		} else {
			missing = append(missing, key)
		}
	}
	var stale []string
	for key := range documented {
		stale = append(stale, key)
	}
	slices.Sort(missing)
	slices.Sort(stale)

	for _, key := range missing {
		t.Errorf("lipseste din openapi.yaml: %s", key)
	}
	for _, key := range stale {
		t.Errorf("e in openapi.yaml, dar nu exista in router: %s", key)
	}
}

// GET /api/manager/openapi.json raspunde fara token, in JSON (L3 2.1).
func TestOpenAPIEndpoint(t *testing.T) {
	router := routerWithoutDB(Dependencies{OpenAPI: openAPIDocument(t)})
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, openAPIPath, nil))

	expectStatus(t, rec, http.StatusOK)
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, vrem application/json", got)
	}
	doc := decode[struct {
		OpenAPI string `json:"openapi"`
	}](t, rec)
	if doc.OpenAPI != "3.1.0" {
		t.Errorf("openapi = %q, vrem 3.1.0", doc.OpenAPI)
	}
}
