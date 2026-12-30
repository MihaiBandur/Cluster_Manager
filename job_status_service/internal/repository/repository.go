package repository

import (
	"context"
	"errors"

	"go.mongodb.org/mongo-driver/v2/bson"

	"job-status-service/internal/model"
)

// ErrNotFound: documentul cerut nu exista.
var ErrNotFound = errors.New("documentul nu exista")
var ErrUnavailable = errors.New("baza de date nu este disponibila")

// Interfetele au doar operatiile de care are nevoie Job Status: utilizatorii si task-urile
// le creeaza Job Management, iar starea unui task o schimba executorul.

// UserRepository: utilizatorii (SP, Tabelul 2), doar pentru citire.
type UserRepository interface {
	// GetMany intoarce documentele cu id-urile date, in ordinea id-urilor.
	// Id-urile care nu exista sunt ignorate.
	GetMany(ctx context.Context, ids []bson.ObjectID) ([]model.User, error)
	// FindByGRPCID cauta documentul contului din A&A Services cu uid-ul dat, sau ErrNotFound.
	FindByGRPCID(ctx context.Context, uid string) (model.User, error)
}

// TaskRepository: rularile de scripturi (SP, Tabelul 6). Singurul camp scris aici este
// notification, prin MarkNotified (L4 2.2, punctul 4).
type TaskRepository interface {
	Get(ctx context.Context, id bson.ObjectID) (model.Task, error)
	// Find intoarce cel mult limit task-uri, sarind primele offset, plus numarul lor total.
	Find(ctx context.Context, f TaskFilter, offset, limit int) ([]model.Task, int, error)
	Unnotified(ctx context.Context, limit int) ([]model.Task, error)
	MarkNotified(ctx context.Context, id bson.ObjectID, state string) (marked bool, err error)
}

type TaskFilter struct {
	UserID    *bson.ObjectID
	State     string
	Status    string
	TargetTip string
}
