package service

import (
	"errors"

	"job-management-service/internal/repository"
)

// defenim o eroare pentru codul 404 pentru o resursa care nu este gasita
type NotFoundError struct {
	Detail string
}

// functie care afiseaza mesajul de eroare
func (e *NotFoundError) Error() string { return e.Detail }

// pentru un NotFoundError se intoarce defapt  repository.ErrNotFound
func (e *NotFoundError) Unwrap() error { return repository.ErrNotFound }

// ConflictError operatia contrazice starea curenta a resursei, este posibila atunci cand punem un script intr-un calculaotr dintr-un cluster

type ConflictError struct {
	Detail string
}

func (e *ConflictError) Error() string { return e.Detail }

var ErrNotAssigned = errors.New("resursa nu este asignata acestui maintainer")

func notFoundAs(err error, detail string) error {
	if errors.Is(err, repository.ErrNotFound) {
		return &NotFoundError{Detail: detail}
	}
	return err
}
