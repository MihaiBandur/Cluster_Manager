package dto

import (
	"time"

	"job-management-service/internal/httpx"
	"job-management-service/internal/model"
)

// task este reprezentarea unei rulari de script  trimisa clientului.
type Task struct {
	ID           string       `json:"id"`
	IDUser       string       `json:"id_user"`
	IDScript     string       `json:"id_script"`
	Target       ManagedRef   `json:"target"`
	Date         time.Time    `json:"date"`
	State        string       `json:"state"`
	Status       string       `json:"status,omitempty" validate:"optional"`
	Message      string       `json:"message,omitempty" validate:"optional"`
	Results      []TaskResult `json:"results,omitempty" validate:"optional"`
	Notification bool         `json:"notification"`
	Links        httpx.Links  `json:"_links"`
}

// TaskResult este rezultatul pe un calculator (SP, Tabelul 6).
type TaskResult struct {
	IDComp     string     `json:"id_comp"`
	ExitCode   *int       `json:"exit_code"`
	Stdout     string     `json:"stdout"`
	Stderr     string     `json:"stderr"`
	FinishedAt *time.Time `json:"finished_at"`
}

// NewTask construieste reprezentarea link-urile le alege controller-ul.
func NewTask(task model.Task, links httpx.Links) Task {
	representation := Task{
		ID:           task.ID.Hex(),
		IDUser:       task.IDUser.Hex(),
		IDScript:     task.IDScript.Hex(),
		Target:       ManagedRef{ID: task.Target.ID.Hex(), Tip: task.Target.Tip},
		Date:         task.Date,
		State:        task.State,
		Status:       task.Status,
		Message:      task.Message,
		Notification: task.Notification,
		Links:        links,
	}
	if representation.State == "" {
		representation.State = model.TaskPending
	}
	for _, r := range task.Results {
		representation.Results = append(representation.Results, TaskResult{
			IDComp:     r.IDComp.Hex(),
			ExitCode:   r.ExitCode,
			Stdout:     r.Stdout,
			Stderr:     r.Stderr,
			FinishedAt: r.Finished,
		})
	}
	return representation
}
