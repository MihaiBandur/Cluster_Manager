// fisier care se ocupa cu asignarea utilizatorilor pe un cluster sau pe un calculator
package service

import (
	"context"
	"errors"
	"slices"

	"go.mongodb.org/mongo-driver/v2/bson"

	"job-management-service/internal/auth"
	"job-management-service/internal/model"
)

// Asignarea unui maintainer se scrie in doua locuri ca legatura sa poata fi
// parcursa din ambele sensuri: id_users din calculator/cluster si id_comp_clust din utilizator.
type assignTarget struct {
	ref      model.ManagedRef                                              // ce se scrie in id_comp_clust
	notFound string                                                        // mesajul cand calculatorul/clusterul lipseste
	get      func(ctx context.Context) (users []bson.ObjectID, err error)  // lista id_users curenta
	add      func(ctx context.Context, userID bson.ObjectID) (bool, error) //folosit pentru a adauga un user
	remove   func(ctx context.Context, userID bson.ObjectID) (bool, error) // folosit pentru a sterge un user
}

// ne definim tinta ca fiind un calculator adica resusrsa care o sa fie asignate penttru un maintnaer
func (s *Service) computerTarget(id bson.ObjectID) assignTarget {
	return assignTarget{
		ref:      model.ManagedRef{ID: id, Tip: model.TipCalculator},
		notFound: "Calculatorul cerut nu exista.",
		get: func(ctx context.Context) ([]bson.ObjectID, error) {
			computer, err := s.computers.Get(ctx, id)
			return computer.IDUsers, err
		},
		add: func(ctx context.Context, userID bson.ObjectID) (bool, error) {
			return s.computers.AddUser(ctx, id, userID)
		},
		remove: func(ctx context.Context, userID bson.ObjectID) (bool, error) {
			return s.computers.RemoveUser(ctx, id, userID)
		},
	}
}

func (s *Service) clusterTarget(id bson.ObjectID) assignTarget {
	return assignTarget{
		ref:      model.ManagedRef{ID: id, Tip: model.TipCluster},
		notFound: "Clusterul cerut nu exista.",
		get: func(ctx context.Context) ([]bson.ObjectID, error) {
			cluster, err := s.clusters.Get(ctx, id)
			return cluster.IDUsers, err
		},
		add: func(ctx context.Context, userID bson.ObjectID) (bool, error) {
			return s.clusters.AddUser(ctx, id, userID)
		},
		remove: func(ctx context.Context, userID bson.ObjectID) (bool, error) {
			return s.clusters.RemoveUser(ctx, id, userID)
		},
	}
}

// verifica in a&a service ca exista contul, ca are rolul de maintainer si numele primit
func (s *Service) requireMaintainer(ctx context.Context, token, uid, username string) error {
	account, err := s.accounts.FindAccount(ctx, token, uid)
	switch {
	case errors.Is(err, auth.ErrAccountNotFound):
		return &NotFoundError{Detail: "Nu exista niciun cont cu acest uid in A&A Services."}
	case err != nil:
		return err
	case account.Role != auth.RoleMaintainer:
		return &ConflictError{Detail: "Utilizatorul nu are rolul de maintainer in A&A Services."}
	case account.Username != username:
		return &ConflictError{Detail: "Numele de utilizator nu corespunde contului din A&A Services."}
	}
	return nil
}

// findOrCreateUser intoarce documentul din users al contului; la prima asignare il creeaza (SP 1.3).
func (s *Service) findOrCreateUser(ctx context.Context, uid, username string) (model.User, error) {
	user, err := s.users.FindByGRPCID(ctx, uid)
	if isNotFound(err) {
		return s.users.Create(ctx, model.User{IDUserGRPC: uid, UserName: username})
	}
	return user, err
}

func (s *Service) assign(ctx context.Context, token string, target assignTarget, uid, username string) (created bool, err error) {
	// Contul il verificam inaintea tranzactiei: e un apel prin retea si nu vrem sa tinem
	// celelalte asignari blocate cat asteptam raspunsul de la A&A Services.
	if err := s.requireMaintainer(ctx, token, uid, username); err != nil {
		return false, err
	}

	err = s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		if _, err := target.get(ctx); err != nil {
			return notFoundAs(err, target.notFound)
		}
		user, err := s.findOrCreateUser(ctx, uid, username)
		if err != nil {
			return err
		}
		if created, err = target.add(ctx, user.ID); err != nil {
			return err
		}
		_, err = s.users.AddManaged(ctx, user.ID, target.ref)
		return err
	})
	return created, err
}

// scoatem un utilizator de pe o resursa
func (s *Service) unassign(ctx context.Context, target assignTarget, uid string) error {
	return s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		user, err := s.users.FindByGRPCID(ctx, uid)
		if err != nil {
			return notFoundAs(err, "Utilizatorul nu este asignat aici.")
		}
		removed, err := target.remove(ctx, user.ID)
		if err != nil {
			return notFoundAs(err, target.notFound)
		}
		if !removed {
			return &NotFoundError{Detail: "Utilizatorul nu este asignat aici."}
		}
		_, err = s.users.RemoveManaged(ctx, user.ID, target.ref)
		return err
	})
}

// assigned intoarce maintainerii asignati.
func (s *Service) assigned(ctx context.Context, target assignTarget, offset, limit int) ([]model.User, int, error) {
	ids, err := target.get(ctx)
	if err != nil {
		return nil, 0, notFoundAs(err, target.notFound)
	}
	users, err := s.users.GetMany(ctx, ids)
	if err != nil {
		return nil, 0, err
	}
	page, total := paginate(users, offset, limit)
	return page, total, nil
}

// assignedOne intoarce un maintainer asignat
func (s *Service) assignedOne(ctx context.Context, target assignTarget, uid string) (model.User, error) {
	ids, err := target.get(ctx)
	if err != nil {
		return model.User{}, notFoundAs(err, target.notFound)
	}
	user, err := s.users.FindByGRPCID(ctx, uid)
	if err != nil {
		return model.User{}, notFoundAs(err, "Utilizatorul nu este asignat aici.")
	}
	if !slices.Contains(ids, user.ID) {
		return model.User{}, &NotFoundError{Detail: "Utilizatorul nu este asignat aici."}
	}
	return user, nil
}

// Operatiile publice, pe calculatoare si pe clustere.

func (s *Service) AssignToComputer(ctx context.Context, token string, computerID bson.ObjectID, uid, username string) (bool, error) {
	return s.assign(ctx, token, s.computerTarget(computerID), uid, username)
}

func (s *Service) UnassignFromComputer(ctx context.Context, computerID bson.ObjectID, uid string) error {
	return s.unassign(ctx, s.computerTarget(computerID), uid)
}

func (s *Service) ComputerUsers(ctx context.Context, computerID bson.ObjectID, offset, limit int) ([]model.User, int, error) {
	return s.assigned(ctx, s.computerTarget(computerID), offset, limit)
}

func (s *Service) ComputerUser(ctx context.Context, computerID bson.ObjectID, uid string) (model.User, error) {
	return s.assignedOne(ctx, s.computerTarget(computerID), uid)
}

func (s *Service) AssignToCluster(ctx context.Context, token string, clusterID bson.ObjectID, uid, username string) (bool, error) {
	return s.assign(ctx, token, s.clusterTarget(clusterID), uid, username)
}

func (s *Service) UnassignFromCluster(ctx context.Context, clusterID bson.ObjectID, uid string) error {
	return s.unassign(ctx, s.clusterTarget(clusterID), uid)
}

func (s *Service) ClusterUsers(ctx context.Context, clusterID bson.ObjectID, offset, limit int) ([]model.User, int, error) {
	return s.assigned(ctx, s.clusterTarget(clusterID), offset, limit)
}

func (s *Service) ClusterUser(ctx context.Context, clusterID bson.ObjectID, uid string) (model.User, error) {
	return s.assignedOne(ctx, s.clusterTarget(clusterID), uid)
}
