package jobstatus

import (
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// received scoate fara sa astepte tot ce e in coada clientului.
func received(c *client) []string {
	var msgs []string
	for {
		select {
		case msg, ok := <-c.send:
			if !ok {
				return msgs
			}
			msgs = append(msgs, string(msg))
		default:
			return msgs
		}
	}
}

func TestHubBroadcast(t *testing.T) {
	ana, bob := bson.NewObjectID(), bson.NewObjectID()
	h := newHub()
	admin := newClient(bson.ObjectID{}, false)
	maintainer := newClient(ana, true)
	h.add(admin)
	h.add(maintainer)

	if n := h.broadcast(ana, []byte("task-ana")); n != 2 {
		t.Errorf("task-ul anei: livrat la %d clienti, vrem 2", n)
	}
	// L4 2.2, punctul 5: maintainerul nu afla de task-urile altora.
	if n := h.broadcast(bob, []byte("task-bob")); n != 1 {
		t.Errorf("task-ul lui bob: livrat la %d clienti, vrem 1 (doar adminul)", n)
	}
	if got := received(admin); len(got) != 2 {
		t.Errorf("adminul a primit %v", got)
	}
	if got := received(maintainer); len(got) != 1 || got[0] != "task-ana" {
		t.Errorf("maintainerul a primit %v, vrem [task-ana]", got)
	}

	h.remove(maintainer)
	h.remove(maintainer) // a doua oara nu trebuie sa inchida canalul din nou (panic)
	if _, ok := <-maintainer.send; ok {
		t.Error("canalul send trebuia inchis dupa remove")
	}
	if n := h.count(); n != 1 {
		t.Errorf("count = %d, vrem 1", n)
	}
}

// Un client care nu-si goleste coada e deconectat, iar broadcast nu asteapta dupa el.
func TestHubDropsSlowClient(t *testing.T) {
	h := newHub()
	slow := newClient(bson.ObjectID{}, false)
	h.add(slow)
	for range clientBuffer {
		h.broadcast(bson.NewObjectID(), []byte("x"))
	}
	if n := h.broadcast(bson.NewObjectID(), []byte("in plus")); n != 0 {
		t.Errorf("mesajul in plus a fost livrat la %d clienti, vrem 0", n)
	}
	if n := h.count(); n != 0 {
		t.Errorf("count = %d, vrem 0 (clientul lent trebuia scos)", n)
	}
	if got := received(slow); len(got) != clientBuffer {
		t.Errorf("clientul lent a primit %d mesaje inainte de inchidere, vrem %d", len(got), clientBuffer)
	}
}
