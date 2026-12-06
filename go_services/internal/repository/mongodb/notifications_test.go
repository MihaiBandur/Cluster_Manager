package mongodb_test

import (
	"context"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"job-management-service/internal/model"
	"job-management-service/internal/repository/mongodb"
	"job-management-service/internal/repository/mongodb/mongotest"
)

// L4 2.2, punctul 4: notification FALSE sau lipsa inseamna "netrimis".
func TestTaskUnnotified(t *testing.T) {
	db := mongotest.Require(t)
	ctx := context.Background()
	tasks := mongodb.NewTaskRepository(db)
	base := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)

	// Inserate direct: un document fara campul notification nu se poate scrie prin model.
	insert := func(doc bson.D) bson.ObjectID {
		t.Helper()
		res, err := db.Collection("tasks").InsertOne(ctx, append(required(), doc...))
		if err != nil {
			t.Fatal(err)
		}
		return res.InsertedID.(bson.ObjectID)
	}
	newer := insert(bson.D{{Key: "state", Value: "active"}, {Key: "date", Value: base.Add(time.Minute)}, {Key: "notification", Value: false}})
	missing := insert(bson.D{{Key: "state", Value: "pending"}, {Key: "date", Value: base}})
	insert(bson.D{{Key: "state", Value: "finished"}, {Key: "date", Value: base}, {Key: "notification", Value: true}})

	got, err := tasks.Unnotified(ctx, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].ID != missing || got[1].ID != newer {
		t.Fatalf("Unnotified = %v, vrem [%s %s] (campul lipsa inclus, cel mai vechi primul)", ids(got), missing.Hex(), newer.Hex())
	}

	if got, _ := tasks.Unnotified(ctx, 1); len(got) != 1 {
		t.Errorf("cu limit 1 am primit %d task-uri", len(got))
	}
}

// MarkNotified scrie doar daca starea citita de poller e inca cea din document.
func TestTaskMarkNotified(t *testing.T) {
	db := mongotest.Require(t)
	ctx := context.Background()
	tasks := mongodb.NewTaskRepository(db)

	task, err := tasks.Create(ctx, validTask(model.TaskActive))
	if err != nil {
		t.Fatal(err)
	}
	// Executorul a trecut task-ul la finished dupa ce poller-ul a citit "active".
	if marked, err := tasks.MarkNotified(ctx, task.ID, model.TaskPending); err != nil || marked {
		t.Errorf("stare veche: marked = %v, err = %v; vrem false, nil", marked, err)
	}
	if marked, err := tasks.MarkNotified(ctx, task.ID, model.TaskActive); err != nil || !marked {
		t.Errorf("stare curenta: marked = %v, err = %v; vrem true, nil", marked, err)
	}
	if got, _ := tasks.Get(ctx, task.ID); !got.Notification {
		t.Error("notification a ramas false")
	}

	// Un document fara state (pending, SP Tabelul 6) se marcheaza cu starea "".
	res, err := db.Collection("tasks").InsertOne(ctx, append(required(), bson.E{Key: "notification", Value: false}))
	if err != nil {
		t.Fatal(err)
	}
	if marked, err := tasks.MarkNotified(ctx, res.InsertedID.(bson.ObjectID), ""); err != nil || !marked {
		t.Errorf("fara state: marked = %v, err = %v; vrem true, nil", marked, err)
	}

	if marked, err := tasks.MarkNotified(ctx, bson.NewObjectID(), model.TaskActive); err != nil || marked {
		t.Errorf("task inexistent: marked = %v, err = %v; vrem false, nil", marked, err)
	}
}

// required: campurile cerute de validatorul colectiei tasks (02-schema.js).
func required() bson.D {
	return bson.D{
		{Key: "id_user", Value: bson.NewObjectID()},
		{Key: "id_script", Value: bson.NewObjectID()},
		{Key: "target", Value: bson.D{{Key: "tip", Value: model.TipCalculator}, {Key: "id", Value: bson.NewObjectID()}}},
	}
}

func validTask(state string) model.Task {
	return model.Task{
		IDUser: bson.NewObjectID(), IDScript: bson.NewObjectID(), State: state,
		Target: model.ManagedRef{Tip: model.TipCalculator, ID: bson.NewObjectID()},
	}
}

func ids(tasks []model.Task) []string {
	out := make([]string, 0, len(tasks))
	for _, task := range tasks {
		out = append(out, task.ID.Hex())
	}
	return out
}
