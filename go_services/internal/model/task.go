package model

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type Task struct {
	ID           bson.ObjectID `bson:"_id"`
	IDUser       bson.ObjectID `bson:"id_user"`   // documentul din /users al maintainerului
	IDScript     bson.ObjectID `bson:"id_script"` // scriptul rulat
	Target       ManagedRef    `bson:"target"`
	Date         time.Time     `bson:"date"`              // ultima schimbare a starii
	State        string        `bson:"state"`             //poate fi  pending , active , finished
	Status       string        `bson:"status,omitempty"`  // este doar pe cluster
	Message      string        `bson:"message,omitempty"` //spune cum s-a terminat task-ul.
	Results      []TaskResult  `bson:"results,omitempty"`
	Notification bool          `bson:"notification"`
}

// TaskResult este rezultatul rularii pe un calculator
type TaskResult struct {
	IDComp   bson.ObjectID `bson:"id_comp"`
	ExitCode *int          `bson:"exit_code"` // nil daca scriptul a fost oprit (timeout) sau nu a pornit
	Stdout   string        `bson:"stdout"`
	Stderr   string        `bson:"stderr"`
	Finished *time.Time    `bson:"finished"` // numele scris de executor; clientul primeste finished_at
}

// Starile unui task (SP, Tabelul 6).
const (
	TaskPending  = "pending"
	TaskActive   = "active"
	TaskFinished = "finished"
)
