package handler

import (
	"net/http"
	"testing"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"

	"job-management-service/internal/model"
)

// prepareRun pregateste un scenariu de rulare: computer1 si computer3 sunt in cluster1 si au aceeasi
// configuratie (SP 1.2): script1 (activ) si script2 (inactiv). computer2 are doar script1.
// ana (maintainerToken) e asignata pe computer1 si pe cluster1. computer2 nu e al ei.
func prepareRun(t *testing.T, router *gin.Engine) {
	t.Helper()
	for _, s := range []struct{ method, path, body string }{
		{http.MethodPut, script1, activeScript},
		{http.MethodPut, script2, inactiveScript},
		{http.MethodPut, computer1, `{"IP":"10.0.0.1","hostname":"node-1"}`},
		{http.MethodPut, computer2, `{"IP":"10.0.0.2"}`},
		{http.MethodPut, computer3, `{"IP":"10.0.0.3"}`},
		{http.MethodPut, cluster1, `{"nume":"laborator"}`},
		{http.MethodPut, computer1 + "/scripts/" + idOf(script1), ""},
		{http.MethodPut, computer1 + "/scripts/" + idOf(script2), ""},
		{http.MethodPut, computer2 + "/scripts/" + idOf(script1), ""},
		{http.MethodPut, computer3 + "/scripts/" + idOf(script1), ""},
		{http.MethodPut, computer3 + "/scripts/" + idOf(script2), ""},
		{http.MethodPut, cluster1 + "/computers/" + idOf(computer1), ""},
		{http.MethodPut, cluster1 + "/computers/" + idOf(computer3), ""},
	} {
		rec := send(router, s.method, s.path, adminToken, s.body)
		if rec.Code != http.StatusCreated {
			t.Fatalf("%s %s: %d %s", s.method, s.path, rec.Code, rec.Body)
		}
	}
	ana := createUser(t, router, anaUID)
	expectStatus(t, send(router, http.MethodPut, computer1+"/users/"+idOf(ana), adminToken, ""), http.StatusCreated)
	expectStatus(t, send(router, http.MethodPut, cluster1+"/users/"+idOf(ana), adminToken, ""), http.StatusCreated)
}

// taskBody este reprezentarea unui task, citita din JSON.
type taskBody struct {
	ID     string `json:"id"`
	Target struct {
		ID  string `json:"id"`
		Tip string `json:"tip"`
	} `json:"target"`
	State  string `json:"state"`
	Status string `json:"status"`
	Links  map[string]struct {
		Href string `json:"href"`
	} `json:"_links"`
}

// statusURL: adresa Job Status Service din teste (JOB_STATUS_URL), cu "/" la final ca sa
// verificam si ca nu apare "//" in link-uri.
const statusURL = "http://localhost:8081/"

func TestLaunchTask(t *testing.T) {
	fake := &fakeExecutor{}
	router := newTestRouterWith(t, func(deps *Dependencies) {
		deps.Executor = fake
		deps.JobStatusURL = statusURL
	})
	prepareRun(t, router)
	run := computer1 + "/scripts/" + idOf(script1) + "/tasks"

	// 202 Accepted + Location catre task-ul din Job Status Service (monitorul de stare,
	// RFC 9110, 15.3.3; SP 1.3 si L3 2.2 cer Location catre resursa task din Job Status).
	rec := send(router, http.MethodPost, run, maintainerToken, "")
	expectStatus(t, rec, http.StatusAccepted)
	task := decode[taskBody](t, rec)
	wantSelf := "http://localhost:8081/api/status/tasks/" + task.ID
	if rec.Header().Get("Location") != wantSelf || task.State != "pending" {
		t.Errorf("task = %+v, Location %q, vrem %q", task, rec.Header().Get("Location"), wantSelf)
	}
	if task.Links["self"].Href != wantSelf || task.Links["parent"].Href != "http://localhost:8081/api/status/tasks" {
		t.Errorf("self/parent = %+v", task.Links)
	}
	// Scriptul si tinta raman in JMS: link-uri relative la acest serviciu.
	if task.Links["script"].Href != script1 {
		t.Errorf("script = %q, vrem %q", task.Links["script"].Href, script1)
	}
	if task.Target.Tip != "calculator" || task.Target.ID != idOf(computer1) || task.Links["computer"].Href == "" {
		t.Errorf("tinta task-ului: %+v", task)
	}
	// Executorul a primit doar id-ul job-ului (contractul din student-kit).
	if len(fake.jobs) != 1 || fake.jobs[0] != task.ID {
		t.Errorf("job-uri anuntate: %v, vrem [%s]", fake.jobs, task.ID)
	}

	// Pe tot clusterul: target = cluster.
	rec = send(router, http.MethodPost, cluster1+"/scripts/"+idOf(script1)+"/tasks", maintainerToken, "")
	expectStatus(t, rec, http.StatusAccepted)
	if task := decode[taskBody](t, rec); task.Target.Tip != "cluster" || task.Links["cluster"].Href == "" {
		t.Errorf("task pe cluster: %+v", task)
	}

	runSteps(t, router, []step{
		{"adminul nu porneste task-uri", http.MethodPost, run, adminToken, "", http.StatusForbidden, ""},
		{"script inactiv", http.MethodPost, computer1 + "/scripts/" + idOf(script2) + "/tasks", maintainerToken, "", http.StatusConflict, ""},
		{"script inactiv pe cluster", http.MethodPost, cluster1 + "/scripts/" + idOf(script2) + "/tasks", maintainerToken, "", http.StatusConflict, ""},
		{"calculator neasignat", http.MethodPost, computer2 + "/scripts/" + idOf(script1) + "/tasks", maintainerToken, "", http.StatusForbidden, ""},
		{"script inexistent", http.MethodPost, computer1 + "/scripts" + missingID + "/tasks", maintainerToken, "", http.StatusNotFound, ""},
		// Citirea task-urilor s-a mutat in Job Status Service (L3 2.2, SP 1.4).
		{"GET /tasks nu mai exista in JMS", http.MethodGet, basePath + "/tasks", maintainerToken, "", http.StatusNotFound, ""},
		{"GET /tasks/{id} nu mai exista in JMS", http.MethodGet, basePath + "/tasks/" + task.ID, adminToken, "", http.StatusNotFound, ""},
	})

	// Script neinstalat: computer1 e in cluster1, deci scriptul se revoca doar de pe tot clusterul
	// (SP 1.2); apoi nu mai poate fi rulat nici pe calculator, nici pe cluster.
	expectStatus(t, send(router, http.MethodDelete, computer1+"/scripts/"+idOf(script1), adminToken, ""), http.StatusConflict)
	expectStatus(t, send(router, http.MethodDelete, cluster1+"/scripts/"+idOf(script1), adminToken, ""), http.StatusNoContent)
	expectStatus(t, send(router, http.MethodPost, run, maintainerToken, ""), http.StatusConflict)
	expectStatus(t, send(router, http.MethodPost, cluster1+"/scripts/"+idOf(script1)+"/tasks", maintainerToken, ""), http.StatusConflict)

	// Radacina trimite clientul la task-uri in Job Status Service (HATEOAS).
	root := decode[taskBody](t, send(router, http.MethodGet, basePath, maintainerToken, ""))
	if root.Links["tasks"].Href != "http://localhost:8081/api/status/tasks" {
		t.Errorf("link-ul tasks din radacina = %q", root.Links["tasks"].Href)
	}
}

func TestLaunchTaskExecutorModes(t *testing.T) {
	run := computer1 + "/scripts/" + idOf(script1) + "/tasks"

	// Executor oprit: tot 202; task-ul ramane pending, iar executorul il gaseste la scanare.
	router := newTestRouterWith(t, func(deps *Dependencies) { deps.Executor = &fakeExecutor{down: true} })
	prepareRun(t, router)
	rec := send(router, http.MethodPost, run, maintainerToken, "")
	expectStatus(t, rec, http.StatusAccepted)
	if task := decode[taskBody](t, rec); task.State != "pending" {
		t.Errorf("task cu executorul oprit = %+v, vrem pending", task)
	}

	// Mod mock (fara executor sau Job Status Service): 202 cu un task simulat, deja terminat.
	router = newTestRouterWith(t, func(deps *Dependencies) { deps.Executor = &fakeExecutor{mock: true} })
	prepareRun(t, router)
	rec = send(router, http.MethodPost, run, maintainerToken, "")
	expectStatus(t, rec, http.StatusAccepted)
	task := decode[taskBody](t, rec)
	if task.State != "finished" || task.Status == "" {
		t.Errorf("task mock = %+v, vrem finished cu status", task)
	}
	// Fara JOB_STATUS_URL, Location ramane o referinta relativa (RFC 9110, 10.2.2).
	if got := rec.Header().Get("Location"); got != "/api/status/tasks/"+task.ID {
		t.Errorf("Location in modul mock = %q", got)
	}
}

func TestRunLinkForMaintainer(t *testing.T) {
	router := newTestRouter(t)
	prepareRun(t, router)

	// Maintainerul vede actiunea "run" pe scripturile instalate si pe cluster; adminul nu.
	item := func(token string) map[string]any {
		list := getList(t, router, computer1+"/scripts", token)
		return list.Items[0]["_links"].(map[string]any)
	}
	if item(maintainerToken)["run"] == nil || item(adminToken)["run"] != nil {
		t.Errorf("link-ul run: maintainer %v, admin %v", item(maintainerToken), item(adminToken))
	}
	cluster := decode[map[string]any](t, send(router, http.MethodGet, cluster1, maintainerToken, ""))
	if cluster["_links"].(map[string]any)["run"] == nil {
		t.Errorf("clusterul nu are link-ul run pentru maintainer: %v", cluster["_links"])
	}
	// Si pe scripturile clusterului: "run" porneste rularea pe tot clusterul.
	clusterItem := getList(t, router, cluster1+"/scripts", maintainerToken).Items[0]["_links"].(map[string]any)
	if run, _ := clusterItem["run"].(map[string]any); run == nil || run["href"] != cluster1+"/scripts/"+idOf(script1)+"/tasks" {
		t.Errorf("run pe scripturile clusterului: %v", clusterItem)
	}
}

// Link-urile unui task, fara baza de date: JOB_STATUS_URL cu sau fara "/" la final, sau lipsa
// (modul mock, cand link-ul ramane relativ).
func TestTaskLinks(t *testing.T) {
	task := model.Task{
		ID: bson.NewObjectID(), IDScript: bson.NewObjectID(),
		Target: model.ManagedRef{Tip: model.TipCluster, ID: bson.NewObjectID()},
	}
	for _, tt := range []struct{ statusURL, wantCollection string }{
		{"http://localhost:8081", "http://localhost:8081/api/status/tasks"},
		{"http://localhost:8081/", "http://localhost:8081/api/status/tasks"},
		{"", "/api/status/tasks"},
	} {
		links := taskLinks(task, tt.statusURL)
		if links["self"].Href != tt.wantCollection+"/"+task.ID.Hex() || links["parent"].Href != tt.wantCollection {
			t.Errorf("JOB_STATUS_URL %q: self = %q, parent = %q", tt.statusURL, links["self"].Href, links["parent"].Href)
		}
		if links["cluster"].Href != clustersPath+"/"+task.Target.ID.Hex() || links["computer"].Href != "" {
			t.Errorf("JOB_STATUS_URL %q: tinta = %+v", tt.statusURL, links)
		}
	}
}
