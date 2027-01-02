// Package service contine regulile care implica mai multe colectii: legaturile dintre resurse,
// stergerea in cascada si ce vede un maintainer. Operatiile pe o singura colectie (POST, PUT)
// raman in handlere, direct pe repository.
package service

import (
	"job-management-service/internal/auth"
	"job-management-service/internal/executor"
	"job-management-service/internal/repository"
)

// prin variabila Service putem face tot ce trebuie ea este folsote de handlere
type Service struct {
	tx        repository.Transactor
	scripts   repository.ScriptRepository
	computers repository.ComputerRepository
	clusters  repository.ClusterRepository
	users     repository.UserRepository
	tasks     repository.TaskRepository
	accounts  auth.AccountDirectory
	executor  executor.Dispatcher
}

// este folosita o singura data la pornirea serviciului doar ca sa initiliazam varibila service cu funcita new
type Config struct {
	Tx        repository.Transactor
	Scripts   repository.ScriptRepository
	Computers repository.ComputerRepository
	Clusters  repository.ClusterRepository
	Users     repository.UserRepository
	Tasks     repository.TaskRepository
	Accounts  auth.AccountDirectory
	Executor  executor.Dispatcher
}

func New(cfg Config) *Service {
	return &Service{
		tx:        cfg.Tx,
		scripts:   cfg.Scripts,
		computers: cfg.Computers,
		clusters:  cfg.Clusters,
		users:     cfg.Users,
		tasks:     cfg.Tasks,
		accounts:  cfg.Accounts,
		executor:  cfg.Executor,
	}
}

// functie care intoarece nr total de elemente de pe o pagina
// si elementele de pe pagina
func paginate[T any](items []T, offset, limit int) ([]T, int) {
	total := len(items)
	var start int
	if total < offset {
		start = total
	} else {
		start = offset
	}
	var end int
	if (start + limit) < total {
		end = start + limit
	} else {
		end = total
	}
	return items[start:end], total
}
