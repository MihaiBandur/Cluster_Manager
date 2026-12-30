package repository

import (
	"context"
	"errors"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"

	"job-management-service/internal/model"
)

var ErrNotFound = errors.New("documentul nu exista in colectie")
var ErrUnavailable = errors.New("baza de date nu este disponibila")

type DuplicateError struct {
	Field string
}

func (e *DuplicateError) Error() string {
	return fmt.Sprintf("exista deja un document cu aceeasi valoare pentru %s", e.Field)
}

// Repository este accesul la o colectie de documente de tip T
// Implementarea e in fisierul mongodb; handlerele vad doar interfata
type Repository[T any] interface {
	// List intoarce cel mult limit documente, sarind primele offset plus numarul lor total
	List(ctx context.Context, offset, limit int) ([]T, int, error)
	Get(ctx context.Context, id bson.ObjectID) (T, error)
	// GetMany intoarce documentele cu id-urile date
	//Id-urile care nu exista sunt ignorate
	GetMany(ctx context.Context, ids []bson.ObjectID) ([]T, error)
	// Create genereaza un id nou salveaza documentul si il intoarce cu id-ul completat.
	Create(ctx context.Context, doc T) (T, error)
	// Replace inlocuieste campurile proprii ale documentului cu acelasi id sau il creeaza
	// daca nu exista. Listele de legaturi raman neschimbate.
	// created spune care dintre cazuri a avut loc (201 sau 204 in handler)
	Replace(ctx context.Context, doc T) (created bool, err error)
	// Delete sterge documentul si il intoarce asa cum era inainte de stergere.
	Delete(ctx context.Context, id bson.ObjectID) (T, error)
}

type ScriptRepository Repository[model.Script]

// ComputerRepository: calculatoarele si listele lor id_script si id_users
type ComputerRepository interface {
	Repository[model.Computer] //adaugam metodele din interfata Repository

	AddScript(ctx context.Context, computerID, scriptID bson.ObjectID) (added bool, err error)
	RemoveScript(ctx context.Context, computerID, scriptID bson.ObjectID) (removed bool, err error)
	// RemoveScriptEverywhere scoate scriptul de pe toate calculatoarele
	RemoveScriptEverywhere(ctx context.Context, scriptID bson.ObjectID) error
	AddUser(ctx context.Context, computerID, userID bson.ObjectID) (added bool, err error)
	RemoveUser(ctx context.Context, computerID, userID bson.ObjectID) (removed bool, err error)
	RemoveUserEverywhere(ctx context.Context, userID bson.ObjectID) error
}

// ClusterRepository: clusterele si listele lor id_comp si id_users.
type ClusterRepository interface {
	Repository[model.Cluster]
	AddComputer(ctx context.Context, clusterID, computerID bson.ObjectID) (added bool, err error)
	RemoveComputer(ctx context.Context, clusterID, computerID bson.ObjectID) (removed bool, err error)
	RemoveComputerEverywhere(ctx context.Context, computerID bson.ObjectID) error
	AddUser(ctx context.Context, clusterID, userID bson.ObjectID) (added bool, err error)
	RemoveUser(ctx context.Context, clusterID, userID bson.ObjectID) (removed bool, err error)
	RemoveUserEverywhere(ctx context.Context, userID bson.ObjectID) error
	// FindByComputer intoarce clusterul care contine calculatorul sau ErrNotFound.
	FindByComputer(ctx context.Context, computerID bson.ObjectID) (model.Cluster, error)
}

// UserRepository utilizatorii si lista lor id_comp_clust
type UserRepository interface {
	Repository[model.User]
	// FindByGRPCID cauta documentul contului din serviciul de autentificare cu uid-ul dat
	FindByGRPCID(ctx context.Context, uid string) (model.User, error)
	AddManaged(ctx context.Context, userID bson.ObjectID, ref model.ManagedRef) (added bool, err error)
	RemoveManaged(ctx context.Context, userID bson.ObjectID, ref model.ManagedRef) (removed bool, err error)
	// RemoveManagedEverywhere scoate ref din lista tuturor utilizatorilor
	RemoveManagedEverywhere(ctx context.Context, ref model.ManagedRef) error
}

// TaskRepository: rularile de scripturix Task-urile nu se modifica prin acest
// serviciu  deci nu exista operatii de legatura.
type TaskRepository interface {
	Repository[model.Task]
	// ListByUser intoarce task-urile pornite de un utilizator
	ListByUser(ctx context.Context, userID bson.ObjectID, offset, limit int) ([]model.Task, int, error)
}

// Transactor ruleaza mai multe operatii, pe colectii diferite.
type Transactor interface {
	WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}
