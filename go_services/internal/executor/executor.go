// fisier care se ocupa cu trimiterea in executia a unui script pe un calculator/cluster
package executor

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/url"
	"time"
)

const ipcTimeout = 3 * time.Second

var (
	ErrUnavailable = errors.New("executorul nu este disponibil")
	ErrRejected    = errors.New("executorul a refuzat cererea")
)

// Dispatcher anunta executorul ca un job (task) asteapta sa fie rulat.
type Dispatcher interface {
	//trimte spre executie un task catre executor
	Run(ctx context.Context, jobID string) error
	// verfica daca executorul raspunde la cereri este folosit la inceput
	Health(ctx context.Context) error
	// Mock spune daca serviciul ruleaza fara executor; atunci task-urile sunt simulate.
	Mock() bool
}

// mock nu trimite nimic; serviciul raspunde cu task-uri simulate.
type mock struct{}

// socketClient trimite cererile pe socketul Unix al executorului.
type socketClient struct {
	path string
}

type reply struct {
	Status string `json:"status"`
	Error  string `json:"error"`
}

// se decide daca vom folosi un executor real sau vom simula excutia scripturilor
func New(socketPath, jobStatusURL string) (Dispatcher, string) {
	if socketPath == "" {
		return mock{}, "IPC_SOCKET_PATH nu e setat"
	}
	if u, err := url.Parse(jobStatusURL); jobStatusURL == "" || err != nil || !u.IsAbs() {
		return mock{}, "JOB_STATUS_URL lipseste sau nu e o adresa absoluta"
	}
	return &socketClient{socketPath}, ""
}

func (mock) Run(ctx context.Context, jobID string) error { return nil }
func (mock) Health(ctx context.Context) error            { return nil }
func (mock) Mock() bool                                  { return true }

func (s *socketClient) Mock() bool { return false }

// Run: {"type": "run", "job_id": "..."} -> {"status": "accepted", ...}
func (s *socketClient) Run(ctx context.Context, jobID string) error {
	reply, err := s.request(ctx, map[string]string{"type": "run", "job_id": jobID})
	if err != nil {
		return err
	}
	if reply.Status != "accepted" {
		return fmt.Errorf("%w: %s", ErrRejected, reply.Error)
	}
	return nil
}

// Health: {"type": "health"} -> {"status": "ready", ...}
func (s *socketClient) Health(ctx context.Context) error {
	reply, err := s.request(ctx, map[string]string{"type": "health"})
	if err != nil {
		return err
	}
	if reply.Status != "ready" {
		return fmt.Errorf("%w: %s", ErrRejected, reply.Error)
	}
	return nil
}

// request deschide o conexiune, trimite o linie JSON si citeste linia de raspuns.
func (s *socketClient) request(ctx context.Context, message map[string]string) (reply, error) {
	ctx, cancel := context.WithTimeout(ctx, ipcTimeout)
	defer cancel()

	//deschidem socket-ul unix
	var dialer net.Dialer
	conn, err := dialer.DialContext(ctx, "unix", s.path)
	if err != nil {
		return reply{}, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	defer conn.Close()

	//aplicam acceasi limita ca mai sus
	deadline, _ := ctx.Deadline()
	conn.SetDeadline(deadline)

	line, err := json.Marshal(message)
	if err != nil {
		return reply{}, err
	}
	if _, err = conn.Write(append(line, '\n')); err != nil {
		return reply{}, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	answer, err := bufio.NewReader(conn).ReadBytes('\n')
	if err != nil {
		return reply{}, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	var r reply
	if err := json.Unmarshal(answer, &r); err != nil {
		return reply{}, fmt.Errorf("%w: raspuns invalid %q", ErrUnavailable, answer)
	}
	return r, nil
}
