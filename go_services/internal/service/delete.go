// in acest fisier ne asiguram sa stergem cu ajutorrul tranzactieti deoare ce vrem sa ne asiguram
// ca odata ce stergem un obiect ii stergem si legaturile
package service

import (
	"context"
	"errors"

	"go.mongodb.org/mongo-driver/v2/bson"

	"job-management-service/internal/model"
	"job-management-service/internal/repository"
)

// ne asiguram ca stergem documetul de pe toate calculatoarele si pe el inclusiv
func (s *Service) DeleteScript(ctx context.Context, id bson.ObjectID) (script model.Script, err error) {
	err = s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		if script, err = s.scripts.Delete(ctx, id); err != nil {
			return notFoundAs(err, "Nu exista documentul")
		}
		return s.computers.RemoveScriptEverywhere(ctx, id)
	})

	return script, err
}

// ne asiguram ca stergem calculaorul de pe toate clusterler, de la toti users care il au, si pe el insusi
func (s *Service) DeleteComputer(ctx context.Context, id bson.ObjectID) (computer model.Computer, err error) {
	err = s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		if computer, err = s.computers.Delete(ctx, id); err != nil {
			return notFoundAs(err, "nu exista calculatorul")
		}
		if err = s.clusters.RemoveComputerEverywhere(ctx, id); err != nil {
			return err
		}
		return s.users.RemoveManagedEverywhere(ctx, model.ManagedRef{ID: id, Tip: model.TipCalculator})

	})
	return computer, err
}

// ne asiguram ca stergem tot clusterul pe el inclsuiv si de la utilizatoru sai
func (s *Service) DeleteCluster(ctx context.Context, id bson.ObjectID) (cluster model.Cluster, err error) {
	err = s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		if cluster, err = s.clusters.Delete(ctx, id); err != nil {
			return notFoundAs(err, "Clusterul cerut nu exista.")
		}
		return s.users.RemoveManagedEverywhere(ctx, model.ManagedRef{ID: id, Tip: model.TipCluster})
	})
	return cluster, err
}

// DeleteUser sterge documentul din MongoDB si asignarile lui; contul din A&A Services ramane.
func (s *Service) DeleteUser(ctx context.Context, id bson.ObjectID) (user model.User, err error) {
	err = s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		if user, err = s.users.Delete(ctx, id); err != nil {
			return notFoundAs(err, "nu exista user-ul")
		}
		if err := s.computers.RemoveUserEverywhere(ctx, id); err != nil {
			return err
		}
		return s.clusters.RemoveUserEverywhere(ctx, id)
	})
	return user, err
}

func isNotFound(err error) bool {
	return errors.Is(err, repository.ErrNotFound)
}
