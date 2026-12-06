package jobstatus

import (
	"context"
	"encoding/json"
	"job-management-service/internal/httpx"
	"job-management-service/internal/model"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

const (
	pollInterval = 2 * time.Second // cat de des citeste poller-ul colectia tasks (L4 2.2, punctul 4)
	pollBatch    = 100             // cate task-uri trimite cel mult la o trecere; restul la urmatoarea

)

type notificationSource interface {
	Unnotified(ctx context.Context, limit int) ([]model.Task, error)
	MarkNotified(ctx context.Context, id bson.ObjectID, state string) (marked bool, err error)
}

type Notifcation struct {
	ID     string      `json:"id"`
	State  string      `json:"state"`
	Status string      `json:"status,omitempty"`
	Links  httpx.Links `json:"_links"`
}

func newNotification(task model.Task) Notifcation {
	summary := newTaskSummary(task, "")
	return Notifcation{
		ID:     summary.ID,
		State:  summary.State,
		Status: summary.Status,
		Links: httpx.Links{
			"self": summary.Links["self"],
		},
	}
}

type poller struct {
	source   notificationSource
	hub      *hub
	interval time.Duration
}

func newPoller(source notificationSource, h *hub, interval time.Duration) *poller {
	return &poller{source: source, hub: h, interval: interval}
}

func (p *poller) run(ctx context.Context) {
	ticker := time.NewTicker(p.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := p.poll(ctx); err != nil {
				log.Printf("poller: %v", err) // trecerea urmatoare reia ce a ramas nemarcat
			}
		}
	}
}

func (p *poller) poll(ctx context.Context) error {
	tasks, err := p.source.Unnotified(ctx, pollBatch)
	if err != nil {
		return err
	}
	for _, task := range tasks {
		msg, err := json.Marshal(newNotification(task))
		if err != nil {
			return err
		}
		// Se marcheaza si cand nu e nimeni conectat: notificarile sunt pentru schimbarile
		// facute "pe durata unei conexiuni active" (L4, sectiunea 2, punctul 3); starea
		// ramane oricum vizibila prin GET /tasks.
		p.hub.broadcast(task.IDUser, msg)
		// Conditia pe stare: daca executorul a schimbat-o intre timp (si a pus notification
		// false), documentul ramane nemarcat, iar starea noua pleaca la trecerea urmatoare.
		if _, err := p.source.MarkNotified(ctx, task.ID, task.State); err != nil {
			return err
		}
	}
	return nil
}
