package jobstatus

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"job-management-service/internal/model"
	"job-management-service/internal/repository/mongodb"
	"job-management-service/internal/repository/mongodb/mongotest"
)

// fakeSource tine task-urile in memorie, ca testele poller-ului sa nu aiba nevoie de MongoDB.
type fakeSource struct {
	mu     sync.Mutex
	tasks  []model.Task
	marked map[bson.ObjectID]string // id -> starea cu care a fost marcat
	err    error
	polls  int
}

func (f *fakeSource) Unnotified(_ context.Context, limit int) ([]model.Task, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.polls++
	if f.err != nil {
		return nil, f.err
	}
	var out []model.Task
	for _, task := range f.tasks {
		if _, done := f.marked[task.ID]; !done && len(out) < limit {
			out = append(out, task)
		}
	}
	return out, nil
}

func (f *fakeSource) MarkNotified(_ context.Context, id bson.ObjectID, state string) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.marked == nil {
		f.marked = map[bson.ObjectID]string{}
	}
	f.marked[id] = state
	return true, nil
}

func TestPollSendsAndMarks(t *testing.T) {
	ana := bson.NewObjectID()
	exitCode := 0
	pending := model.Task{ID: bson.NewObjectID(), IDUser: ana} // fara state: pending
	finished := model.Task{
		ID: bson.NewObjectID(), IDUser: ana, State: model.TaskFinished, Status: "succeeded",
		Results: []model.TaskResult{{Status: "succeeded", ExitCode: &exitCode, Stdout: "secret\n"}},
	}
	source := &fakeSource{tasks: []model.Task{pending, finished}}
	h := newHub()
	admin := newClient(bson.ObjectID{}, false)
	h.add(admin)

	if err := newPoller(source, h, time.Hour).poll(context.Background()); err != nil {
		t.Fatal(err)
	}

	msgs := received(admin)
	if len(msgs) != 2 {
		t.Fatalf("adminul a primit %d mesaje, vrem 2: %v", len(msgs), msgs)
	}
	var first map[string]any
	if err := json.Unmarshal([]byte(msgs[0]), &first); err != nil {
		t.Fatal(err)
	}
	if first["state"] != model.TaskPending || first["status"] != nil {
		t.Errorf("notificarea pending = %s", msgs[0])
	}

	// L4 2.2, punctul 7: finished are status si self, dar nu si iesirea scriptului.
	var second struct {
		ID      string         `json:"id"`
		State   string         `json:"state"`
		Status  string         `json:"status"`
		Results any            `json:"results"`
		Links   map[string]any `json:"_links"`
	}
	if err := json.Unmarshal([]byte(msgs[1]), &second); err != nil {
		t.Fatal(err)
	}
	if second.ID != finished.ID.Hex() || second.State != model.TaskFinished || second.Status != "succeeded" {
		t.Errorf("notificarea finished = %s", msgs[1])
	}
	if second.Results != nil {
		t.Errorf("notificarea contine results: %s", msgs[1])
	}
	self, _ := second.Links["self"].(map[string]any)
	if self["href"] != taskHref(finished.ID) {
		t.Errorf("self = %v, vrem %s", self["href"], taskHref(finished.ID))
	}

	// Fiecare task e marcat cu starea citita ("" pentru cel fara state).
	if state, ok := source.marked[pending.ID]; !ok || state != "" {
		t.Errorf("pending marcat cu %q (%v)", state, ok)
	}
	if state := source.marked[finished.ID]; state != model.TaskFinished {
		t.Errorf("finished marcat cu %q", state)
	}

	// A doua trecere nu mai trimite nimic: totul e marcat.
	if err := newPoller(source, h, time.Hour).poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	if msgs := received(admin); len(msgs) != 0 {
		t.Errorf("a doua trecere a retrimis %v", msgs)
	}
}

func TestPollReturnsSourceError(t *testing.T) {
	failure := errors.New("baza de date picata")
	err := newPoller(&fakeSource{err: failure}, newHub(), time.Hour).poll(context.Background())
	if !errors.Is(err, failure) {
		t.Errorf("err = %v, vrem eroarea sursei", err)
	}
}

// run face treceri la fiecare interval si se opreste cand ctx e anulat.
func TestPollerRunStops(t *testing.T) {
	source := &fakeSource{}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		newPoller(source, newHub(), 5*time.Millisecond).run(ctx)
		close(done)
	}()
	waitFor(t, "cel putin doua treceri", func() bool {
		source.mu.Lock()
		defer source.mu.Unlock()
		return source.polls >= 2
	})
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("run nu s-a oprit dupa cancel")
	}
}

// Cap-coada: task nou in MongoDB -> notificare pe WebSocket -> notification = true.
func TestPollerEndToEnd(t *testing.T) {
	db := mongotest.Require(t)
	tasks := mongodb.NewTaskRepository(db)
	server, h := newWSServer(t, Dependencies{})
	conn, _, err := dial(server, createSession(t, server, adminToken), "")
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	// Ca JMS: un task nou are state pending si notification false (L4 2.2, punctul 2).
	task, err := tasks.Create(context.Background(), model.Task{
		IDUser: bson.NewObjectID(), IDScript: bson.NewObjectID(), State: model.TaskPending,
		Target: model.ManagedRef{Tip: model.TipCalculator, ID: bson.NewObjectID()},
	})
	if err != nil {
		t.Fatal(err)
	}
	p := newPoller(tasks, h, time.Hour)
	if err := p.poll(context.Background()); err != nil {
		t.Fatal(err)
	}

	// Citim JSON-ul asa cum il primeste clientul (L4 2.2, punctul 7), nu tipul Go.
	var got struct {
		ID    string `json:"id"`
		State string `json:"state"`
	}
	if err := json.Unmarshal([]byte(readText(t, conn)), &got); err != nil {
		t.Fatal(err)
	}
	if got.ID != task.ID.Hex() || got.State != model.TaskPending {
		t.Errorf("notificare = %+v", got)
	}
	stored, err := tasks.Get(context.Background(), task.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !stored.Notification {
		t.Error("dupa trimitere, notification a ramas false")
	}
	if left, _ := tasks.Unnotified(context.Background(), 10); len(left) != 0 {
		t.Errorf("au ramas %d task-uri nenotificate", len(left))
	}
}
