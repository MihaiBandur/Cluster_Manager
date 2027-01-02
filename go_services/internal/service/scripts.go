package service

import (
	"context"
	"slices"

	"go.mongodb.org/mongo-driver/v2/bson"

	"job-management-service/internal/auth"
	"job-management-service/internal/model"
)

func (s *Service) InstallScript(ctx context.Context, computerID, scriptID bson.ObjectID) (created bool, err error) {
	err = s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		//verificam daca mai intai exista calculatorul pe care vrem sa incarcam
		if _, err := s.computers.Get(ctx, computerID); err != nil {
			return notFoundAs(err, "Calculaorul nu exista")
		}
		//verificam daca exista scriptul
		if _, err := s.scripts.Get(ctx, scriptID); err != nil {
			return notFoundAs(err, "scriptul nu exista nasol trebuie sa il creezi")
		}
		//verificam daca calculatorul exista pe un cluster sau nu
		if err := s.requireNoCluster(ctx, computerID); err != nil {
			return err
		}
		created, err = s.computers.AddScript(ctx, computerID, scriptID)
		return err
	})
	return created, err
}

// UninstallScript revoca scriptul de pe calculator
func (s *Service) UninstallScript(ctx context.Context, computerID, scriptID bson.ObjectID) error {
	return s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		//vedem mai intai daca calculatrul se afla intr-un cluster sau nu
		if err := s.requireNoCluster(ctx, computerID); err != nil {
			return err
		}

		removed, err := s.computers.RemoveScript(ctx, computerID, scriptID)
		if err != nil {
			return notFoundAs(err, "Calculatorul cerut nu exista.")
		}
		if !removed {
			return &NotFoundError{Detail: "Scriptul nu este instalat pe acest calculator."}
		}
		return nil
	})
}

// ComputerScripts scripturile instalate pe un calculator
func (s *Service) ComputerScripts(ctx context.Context, identity auth.Identity, computerID bson.ObjectID, isActive *bool, offset, limit int) ([]model.Script, int, error) {
	computer, err := s.GetComputer(ctx, identity, computerID)
	if err != nil {
		return nil, 0, err
	}
	scripts, err := s.scripts.GetMany(ctx, computer.IDScript)
	if err != nil {
		return nil, 0, err
	}
	page, total := paginate(filterActive(scripts, isActive), offset, limit)
	return page, total, nil
}

// filterActive pastreaza doar scripturile cu is_active cerut
func filterActive(scripts []model.Script, isActive *bool) []model.Script {
	if isActive == nil {
		return scripts
	}
	filtered := make([]model.Script, 0, len(scripts))
	for _, script := range scripts {
		if script.IsActive == *isActive {
			filtered = append(filtered, script)
		}
	}
	return filtered
}

// ComputerScript un singur script instalat pe calculator; 404 daca nu e instalat.
func (s *Service) ComputerScript(ctx context.Context, identity auth.Identity, computerID, scriptID bson.ObjectID) (model.Script, error) {
	computer, err := s.GetComputer(ctx, identity, computerID)
	if err != nil {
		return model.Script{}, err
	}
	if !slices.Contains(computer.IDScript, scriptID) {
		return model.Script{}, &NotFoundError{Detail: "Scriptul nu este instalat pe acest calculator."}
	}
	script, err := s.scripts.Get(ctx, scriptID)
	return script, notFoundAs(err, "Scriptul cerut nu exista.")
}
