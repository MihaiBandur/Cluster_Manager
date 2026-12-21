package service

import (
	"context"
	"errors"
	"slices"

	"go.mongodb.org/mongo-driver/v2/bson"

	"job-management-service/internal/auth"
	"job-management-service/internal/model"
	"job-management-service/internal/repository"
)

// Reguli pentru clustere (SP 1.2): toate calculatoarele dintr-un cluster au aceeasi configuratie,
// adica aceleasi valori in id_script. De aceea:
//   - un calculator poate fi intr-un singur cluster;
//   - intra in cluster doar daca are aceleasi scripturi ca celelalte calculatoare de acolo (altfel 409);
//   - scripturile unui calculator din cluster se schimba doar prin cluster (o cerere pe calculator: 409);
//   - instalarea/revocarea pe cluster actualizeaza id_script la toate calculatoarele lui, intr-o tranzactie.

// AddComputerToCluster adauga calculatorul in cluster (SP 1.3). created e false daca era deja acolo.
func (s *Service) AddComputerToCluster(ctx context.Context, clusterID, computerID bson.ObjectID) (created bool, err error) {
	err = s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		cluster, err := s.clusters.Get(ctx, clusterID)
		if err != nil {
			return notFoundAs(err, "Clusterul cerut nu exista.")
		}
		computer, err := s.computers.Get(ctx, computerID)
		if err != nil {
			return notFoundAs(err, "Calculatorul cerut nu exista.")
		}
		current, err := s.clusters.FindByComputer(ctx, computerID)
		switch {
		case err == nil && current.ID == clusterID:
			created = false // era deja aici: 204, fara alte verificari (PUT idempotent)
			return nil
		case err == nil:
			return &ConflictError{Detail: "Calculatorul face deja parte din clusterul " + current.Nume + "; scoate-l intai de acolo."}
		case !errors.Is(err, repository.ErrNotFound):
			return err
		}
		if err := s.requireSameScripts(ctx, cluster, computer); err != nil {
			return err
		}
		created, err = s.clusters.AddComputer(ctx, clusterID, computerID)
		return err
	})
	return created, err
}

// requireSameScripts: calculatorul intra in cluster doar cu aceeasi configuratie ca celelalte (SP 1.2).
// Intr-un cluster gol, primul calculator aduce configuratia lui.
func (s *Service) requireSameScripts(ctx context.Context, cluster model.Cluster, computer model.Computer) error {
	if len(cluster.IDComp) == 0 {
		return nil
	}
	// Toate au aceleasi scripturi, deci e suficient sa comparam cu unul dintre ele.
	reference, err := s.computers.Get(ctx, cluster.IDComp[0])
	if err != nil {
		return err
	}
	if !sameIDs(reference.IDScript, computer.IDScript) {
		return &ConflictError{Detail: "Calculatorul nu are aceleasi scripturi instalate ca celelalte calculatoare din clusterul " +
			cluster.Nume + "; instaleaza sau revoca intai scripturile pe calculator, ca sa fie la fel."}
	}
	return nil
}

// sameIDs compara doua liste ca multimi (id_script nu are duplicate: se scrie cu $addToSet).
func sameIDs(a, b []bson.ObjectID) bool {
	if len(a) != len(b) {
		return false
	}
	for _, id := range a {
		if !slices.Contains(b, id) {
			return false
		}
	}
	return true
}

// ClusterOfComputer intoarce clusterul din care face parte calculatorul; inCluster e false daca nu e in niciunul.
func (s *Service) ClusterOfComputer(ctx context.Context, computerID bson.ObjectID) (cluster model.Cluster, inCluster bool, err error) {
	cluster, err = s.clusters.FindByComputer(ctx, computerID)
	switch {
	case err == nil:
		return cluster, true, nil
	case errors.Is(err, repository.ErrNotFound):
		return model.Cluster{}, false, nil
	}
	return model.Cluster{}, false, err
}

// requireNoCluster: 409 daca acel calculator e intr-un cluster (SP 1.2: "o cerere de modificare a
// proprietatii id_script pentru un singur calculator din cluster primeste raspunsul 409 Conflict").
func (s *Service) requireNoCluster(ctx context.Context, computerID bson.ObjectID) error {
	cluster, inCluster, err := s.ClusterOfComputer(ctx, computerID)
	if err != nil {
		return err
	}
	if inCluster {
		return &ConflictError{Detail: "Calculatorul face parte din clusterul " + cluster.Nume +
			"; scripturile lui se instaleaza si se revoca doar la nivelul clusterului."}
	}
	return nil
}

// InstallScriptOnCluster instaleaza scriptul pe toate calculatoarele din cluster, intr-o singura
// tranzactie (SP 1.2). created e false daca scriptul era deja instalat peste tot.
func (s *Service) InstallScriptOnCluster(ctx context.Context, clusterID, scriptID bson.ObjectID) (created bool, err error) {
	err = s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		created = false // tranzactia se poate relua: pornim de la zero de fiecare data
		cluster, err := s.clusters.Get(ctx, clusterID)
		if err != nil {
			return notFoundAs(err, "Clusterul cerut nu exista.")
		}
		if _, err := s.scripts.Get(ctx, scriptID); err != nil {
			return notFoundAs(err, "Scriptul cerut nu exista.")
		}
		// Configuratia clusterului e cea a calculatoarelor lui; fara calculatoare nu are unde fi scrisa.
		if len(cluster.IDComp) == 0 {
			return &ConflictError{Detail: "Clusterul nu are niciun calculator; adauga intai calculatoare."}
		}
		for _, computerID := range cluster.IDComp {
			added, err := s.computers.AddScript(ctx, computerID, scriptID)
			if err != nil {
				return err
			}
			created = created || added
		}
		return nil
	})
	return created, err
}

// UninstallScriptFromCluster revoca scriptul de pe toate calculatoarele din cluster, intr-o tranzactie.
func (s *Service) UninstallScriptFromCluster(ctx context.Context, clusterID, scriptID bson.ObjectID) error {
	return s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		cluster, err := s.clusters.Get(ctx, clusterID)
		if err != nil {
			return notFoundAs(err, "Clusterul cerut nu exista.")
		}
		removedAny := false
		for _, computerID := range cluster.IDComp {
			removed, err := s.computers.RemoveScript(ctx, computerID, scriptID)
			if err != nil {
				return err
			}
			removedAny = removedAny || removed
		}
		if !removedAny {
			return &NotFoundError{Detail: "Scriptul nu este instalat pe acest cluster."}
		}
		return nil
	})
}

// clusterScriptIDs: scripturile instalate pe toate calculatoarele din cluster (doar pe acestea
// se poate lansa un task pe cluster, SP 1.3). Un cluster fara calculatoare nu are scripturi.
func (s *Service) clusterScriptIDs(ctx context.Context, cluster model.Cluster) ([]bson.ObjectID, error) {
	computers, err := s.computers.GetMany(ctx, cluster.IDComp)
	if err != nil || len(computers) == 0 {
		return nil, err
	}
	ids := slices.Clone(computers[0].IDScript)
	for _, computer := range computers[1:] {
		ids = slices.DeleteFunc(ids, func(id bson.ObjectID) bool { return !slices.Contains(computer.IDScript, id) })
	}
	return ids, nil
}

// ClusterScripts: GET /clusters/{id}/scripts, cu filtrul optional ?isActive (ca la calculatoare).
func (s *Service) ClusterScripts(ctx context.Context, identity auth.Identity, clusterID bson.ObjectID, isActive *bool, offset, limit int) ([]model.Script, int, error) {
	cluster, err := s.GetCluster(ctx, identity, clusterID)
	if err != nil {
		return nil, 0, err
	}
	ids, err := s.clusterScriptIDs(ctx, cluster)
	if err != nil {
		return nil, 0, err
	}
	scripts, err := s.scripts.GetMany(ctx, ids)
	if err != nil {
		return nil, 0, err
	}
	page, total := paginate(filterActive(scripts, isActive), offset, limit)
	return page, total, nil
}

// ClusterScript: un script instalat pe cluster; 404 daca nu e instalat pe toate calculatoarele lui.
func (s *Service) ClusterScript(ctx context.Context, identity auth.Identity, clusterID, scriptID bson.ObjectID) (model.Script, error) {
	cluster, err := s.GetCluster(ctx, identity, clusterID)
	if err != nil {
		return model.Script{}, err
	}
	ids, err := s.clusterScriptIDs(ctx, cluster)
	if err != nil {
		return model.Script{}, err
	}
	if !slices.Contains(ids, scriptID) {
		return model.Script{}, &NotFoundError{Detail: "Scriptul nu este instalat pe acest cluster."}
	}
	script, err := s.scripts.Get(ctx, scriptID)
	return script, notFoundAs(err, "Scriptul cerut nu exista.")
}

// RemoveComputerFromCluster elimina calculatorul din cluster (SP 1.3).
func (s *Service) RemoveComputerFromCluster(ctx context.Context, clusterID, computerID bson.ObjectID) error {
	return s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		removed, err := s.clusters.RemoveComputer(ctx, clusterID, computerID)
		if err != nil {
			return notFoundAs(err, "Clusterul cerut nu exista.")
		}
		if !removed {
			return &NotFoundError{Detail: "Calculatorul nu face parte din acest cluster."}
		}
		return nil
	})
}

// ClusterComputers: calculatoarele dintr-un cluster.
func (s *Service) ClusterComputers(ctx context.Context, identity auth.Identity, clusterID bson.ObjectID, offset, limit int) ([]model.Computer, int, error) {
	cluster, err := s.GetCluster(ctx, identity, clusterID)
	if err != nil {
		return nil, 0, err
	}
	computers, err := s.computers.GetMany(ctx, cluster.IDComp)
	if err != nil {
		return nil, 0, err
	}
	page, total := paginate(computers, offset, limit)
	return page, total, nil
}

// ClusterComputer: un calculator din cluster; 404 daca nu face parte din el.
func (s *Service) ClusterComputer(ctx context.Context, identity auth.Identity, clusterID, computerID bson.ObjectID) (model.Computer, error) {
	cluster, err := s.GetCluster(ctx, identity, clusterID)
	if err != nil {
		return model.Computer{}, err
	}
	if !slices.Contains(cluster.IDComp, computerID) {
		return model.Computer{}, &NotFoundError{Detail: "Calculatorul nu face parte din acest cluster."}
	}
	computer, err := s.computers.Get(ctx, computerID)
	return computer, notFoundAs(err, "Calculatorul cerut nu exista.")
}
