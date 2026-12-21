package jobstatus

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"

	"job-management-service/internal/auth"
	"job-management-service/internal/model"
	"job-management-service/internal/repository/mongodb"
	"job-management-service/internal/repository/mongodb/mongotest"
)

const (
	anaToken   = "token-ana"
	bobToken   = "token-bob"
	ghostToken = "token-ghost" // maintainer fara document in users

	anaUID = "0190f2a8-7c1e-7a3b-9d4e-2f6a8b1c3d5e"
	bobUID = "0190f2a8-b0b0-7000-8000-000000000002"
)

// seeded: id-urile create de seedTasks, ca testele sa le poata cere.
type seeded struct {
	anaPending, anaActive, bobFinished bson.ObjectID
}

// newDBRouter: router-ul cu repository-urile reale, pe MongoDB-ul de test (golit inainte).
// Fara MONGO_TESTS=1 testul e sarit (mongotest.Require).
func newDBRouter(t *testing.T) (*gin.Engine, seeded) {
	t.Helper()
	db := mongotest.Require(t)
	tasks, users := mongodb.NewTaskRepository(db), mongodb.NewUserRepository(db)
	ctx := context.Background()

	ana, err := users.Create(ctx, model.User{IDUserGRPC: anaUID, UserName: "ana"})
	if err != nil {
		t.Fatal(err)
	}
	bob, err := users.Create(ctx, model.User{IDUserGRPC: bobUID, UserName: "bob"})
	if err != nil {
		t.Fatal(err)
	}

	var ids seeded
	// Primul task e scris direct, fara state, ca un document pending creat de altcineva:
	// SP, Tabelul 6 spune ca starea lipsa inseamna pending.
	res, err := db.Collection("tasks").InsertOne(ctx, bson.D{
		{Key: "id_user", Value: ana.ID},
		{Key: "id_script", Value: bson.NewObjectID()},
		{Key: "target", Value: bson.D{{Key: "tip", Value: model.TipCalculator}, {Key: "id", Value: bson.NewObjectID()}}},
		{Key: "notification", Value: false},
	})
	if err != nil {
		t.Fatal(err)
	}
	ids.anaPending = res.InsertedID.(bson.ObjectID)

	active, err := tasks.Create(ctx, model.Task{
		IDUser: ana.ID, IDScript: bson.NewObjectID(), Date: time.Now(), State: model.TaskActive,
		Target: model.ManagedRef{Tip: model.TipCluster, ID: bson.NewObjectID()},
	})
	if err != nil {
		t.Fatal(err)
	}
	ids.anaActive = active.ID

	exitCode, finished := 0, time.Now().UTC().Truncate(time.Millisecond)
	done, err := tasks.Create(ctx, model.Task{
		IDUser: bob.ID, IDScript: bson.NewObjectID(), Date: finished, State: model.TaskFinished,
		Status: "succeeded", Message: "1/1 computers succeeded",
		Target: model.ManagedRef{Tip: model.TipCalculator, ID: bson.NewObjectID()},
		Results: []model.TaskResult{{
			IDComp: bson.NewObjectID(), IP: "10.89.0.11", Hostname: "node-1", Status: "succeeded",
			ExitCode: &exitCode, Stdout: "ok\n", Finished: &finished,
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	ids.bobFinished = done.ID

	gin.SetMode(gin.TestMode)
	router := newRouter(Dependencies{
		Validator: fakeValidator{
			adminToken: {UID: "admin", Role: auth.RoleAdmin},
			anaToken:   {UID: anaUID, Role: auth.RoleMaintainer},
			bobToken:   {UID: bobUID, Role: auth.RoleMaintainer},
			ghostToken: {UID: "0190f2a8-0000-7000-8000-00000000dead", Role: auth.RoleMaintainer},
		},
		Tasks: tasks,
		Users: users,
	}, newHub())
	return router, ids
}

// taskList: ce verificam dintr-o pagina de task-uri.
type taskList struct {
	Items []map[string]any `json:"items"`
	Total int              `json:"total_items"`
	Links map[string]struct {
		Href string `json:"href"`
	} `json:"_links"`
}

func decodeBody[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var value T
	if err := json.Unmarshal(rec.Body.Bytes(), &value); err != nil {
		t.Fatalf("corpul nu e JSON valid: %v (%s)", err, rec.Body)
	}
	return value
}

func expectCode(t *testing.T, rec *httptest.ResponseRecorder, want int) {
	t.Helper()
	if rec.Code != want {
		t.Fatalf("status = %d, vrem %d (%s)", rec.Code, want, rec.Body)
	}
}

func idsOf(list taskList) []string {
	ids := make([]string, 0, len(list.Items))
	for _, item := range list.Items {
		ids = append(ids, item["id"].(string))
	}
	return ids
}

// Adminul vede toate task-urile, cele mai noi primele, fara results (L4 2.2, punctul 7).
func TestListTasksAdmin(t *testing.T) {
	router, ids := newDBRouter(t)
	rec := get(router, tasksPath, adminToken)
	expectCode(t, rec, http.StatusOK)
	list := decodeBody[taskList](t, rec)

	want := []string{ids.bobFinished.Hex(), ids.anaActive.Hex(), ids.anaPending.Hex()}
	if got := idsOf(list); len(got) != 3 || got[0] != want[0] || got[1] != want[1] || got[2] != want[2] {
		t.Fatalf("ordinea = %v, vrem %v", got, want)
	}
	if list.Total != 3 {
		t.Errorf("total_items = %d, vrem 3", list.Total)
	}
	first, last := list.Items[0], list.Items[2]
	if first["user_name"] != "bob" || last["user_name"] != "ana" {
		t.Errorf("user_name = %v / %v, vrem bob / ana", first["user_name"], last["user_name"])
	}
	if _, has := first["results"]; has {
		t.Error("lista nu trebuie sa contina results")
	}
	if last["state"] != "pending" {
		t.Errorf("state lipsa = %v, vrem pending", last["state"])
	}
	if target := list.Items[1]["target"].(map[string]any); target["type"] != "cluster" {
		t.Errorf("target.type = %v, vrem cluster", target["type"])
	}
	if list.Links["parent"].Href != basePath {
		t.Errorf("parent = %q, vrem %q", list.Links["parent"].Href, basePath)
	}
}

// Maintainerul vede doar task-urile lui; fara document in users nu vede nimic (punctul 6).
func TestListTasksMaintainer(t *testing.T) {
	router, ids := newDBRouter(t)

	list := decodeBody[taskList](t, get(router, tasksPath, anaToken))
	if got := idsOf(list); len(got) != 2 || got[0] != ids.anaActive.Hex() || got[1] != ids.anaPending.Hex() {
		t.Errorf("ana vede %v", got)
	}

	rec := get(router, tasksPath, ghostToken)
	expectCode(t, rec, http.StatusOK)
	if list := decodeBody[taskList](t, rec); list.Total != 0 || len(list.Items) != 0 {
		t.Errorf("maintainer fara document in users: %d task-uri, vrem 0", list.Total)
	}
}

func TestListTasksFilters(t *testing.T) {
	router, ids := newDBRouter(t)
	for query, want := range map[string]string{
		"?state=pending":       ids.anaPending.Hex(), // si documentul fara state
		"?state=active":        ids.anaActive.Hex(),
		"?status=succeeded":    ids.bobFinished.Hex(),
		"?target_type=cluster": ids.anaActive.Hex(),
	} {
		list := decodeBody[taskList](t, get(router, tasksPath+query, adminToken))
		if got := idsOf(list); len(got) != 1 || got[0] != want {
			t.Errorf("%s: %v, vrem [%s]", query, got, want)
		}
	}

	// Filtrul se pastreaza in link-urile de paginare.
	list := decodeBody[taskList](t, get(router, tasksPath+"?state=pending", adminToken))
	if href := list.Links["self"].Href; href != tasksPath+"?items_per_page=10&page=1&state=pending" {
		t.Errorf("self = %q", href)
	}

	for _, query := range []string{"?state=gata", "?status=ok", "?target_type=calculator"} {
		expectCode(t, get(router, tasksPath+query, adminToken), http.StatusBadRequest)
	}
}

func TestGetTask(t *testing.T) {
	router, ids := newDBRouter(t)

	rec := get(router, taskHref(ids.bobFinished), adminToken)
	expectCode(t, rec, http.StatusOK)
	task := decodeBody[map[string]any](t, rec)
	results := task["results"].([]any)
	if len(results) != 1 {
		t.Fatalf("results = %v, vrem un element", results)
	}
	result := results[0].(map[string]any)
	if result["exit_code"] != 0.0 || result["stdout"] != "ok\n" || result["finished_at"] == nil ||
		result["IP"] != "10.89.0.11" || result["hostname"] != "node-1" || result["output_truncated"] != false {
		t.Errorf("rezultat = %v", result)
	}
	if task["message"] != "1/1 computers succeeded" {
		t.Errorf("message = %v", task["message"])
	}
	links := task["_links"].(map[string]any)
	if links["parent"].(map[string]any)["href"] != tasksPath {
		t.Errorf("parent = %v", links["parent"])
	}

	// Un task pending are results gol, nu lipsa.
	pending := decodeBody[map[string]any](t, get(router, taskHref(ids.anaPending), anaToken))
	if results, ok := pending["results"].([]any); !ok || len(results) != 0 {
		t.Errorf("results pentru pending = %v, vrem []", pending["results"])
	}

	// L4 2.2, punctul 5: task-ul altui utilizator -> 403.
	expectCode(t, get(router, taskHref(ids.bobFinished), anaToken), http.StatusForbidden)
	expectCode(t, get(router, taskHref(ids.anaPending), ghostToken), http.StatusForbidden)
	expectCode(t, get(router, taskHref(ids.bobFinished), bobToken), http.StatusOK)

	expectCode(t, get(router, taskHref(bson.NewObjectID()), adminToken), http.StatusNotFound)
	expectCode(t, get(router, tasksPath+"/abc", adminToken), http.StatusBadRequest)
	expectCode(t, get(router, taskHref(ids.anaPending), ""), http.StatusUnauthorized)
}
