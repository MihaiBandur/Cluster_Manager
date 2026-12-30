package jobstatus

import (
	"sync"

	"go.mongodb.org/mongo-driver/v2/bson"
)

const clientBuffer = 16

// client este o conexiune WebSocket deschisa, asa cum o vede hub-ul.
type client struct {
	owner      bson.ObjectID // documentul din users al utilizatorului (L4 2.2, punctul 6)
	restricted bool          // maintainer: primeste doar notificarile task-urilor proprii
	send       chan []byte   // mesajele care asteapta sa fie scrise pe conexiune
}

func newClient(owner bson.ObjectID, restrcted bool) *client {
	return &client{
		owner:      owner,
		restricted: restrcted,
		send:       make(chan []byte, clientBuffer),
	}
}

func (c *client) wants(taskOwner bson.ObjectID) bool {
	return !c.restricted || c.owner == taskOwner
}

type hub struct {
	mu      sync.Mutex
	clients map[*client]struct{}
}

func newHub() *hub {
	return &hub{clients: map[*client]struct{}{}}
}

func (h *hub) add(c *client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.clients[c] = struct{}{}
}

func (h *hub) remove(c *client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.drop(c)
}

func (h *hub) drop(c *client) {
	if _, ok := h.clients[c]; !ok {
		return
	}
	delete(h.clients, c)
	close(c.send) // writePump vede canalul inchis, trimite Close si opreste conexiunea
}

func (h *hub) broadcast(taskOwner bson.ObjectID, msg []byte) (delivered int) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for c := range h.clients {
		if !c.wants(taskOwner) {
			continue
		}
		select {
		case c.send <- msg:
			delivered++
		default:
			h.drop(c) // stergerea din map in timpul range-ului e permisa in Go
		}
	}
	return delivered
}

func (h *hub) count() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.clients)
}
