package ws

import (
	"testing"
	"time"

	"go.uber.org/zap"
)

// newTestClient builds a Client suitable for hub tests. The hub only touches the
// send channel and rooms map, never the websocket connection, so conn is left
// nil here.
func newTestClient(h *Hub, buffer int) *Client {
	return &Client{
		hub:    h,
		send:   make(chan []byte, buffer),
		rooms:  make(map[string]struct{}),
		remote: "test",
	}
}

func startHub(t *testing.T) *Hub {
	t.Helper()
	h := NewHub(zap.NewNop())
	go h.Run()
	t.Cleanup(h.Stop)
	return h
}

func TestHub_BroadcastDeliversToSubscribers(t *testing.T) {
	h := startHub(t)

	c := newTestClient(h, 4)
	h.Register(c)
	h.Subscribe(c, "device:sensor-001")
	// Give the hub goroutine a moment to process register/subscribe.
	waitForRoom(t, h, "device:sensor-001", 1)

	h.Broadcast("sensor_data", "device:sensor-001", map[string]any{"temperature": 25.5})

	select {
	case data := <-c.send:
		if len(data) == 0 {
			t.Fatal("received empty message")
		}
	case <-time.After(time.Second):
		t.Fatal("subscriber did not receive broadcast")
	}
}

func TestHub_BroadcastSkipsNonSubscribers(t *testing.T) {
	h := startHub(t)

	sub := newTestClient(h, 4)
	other := newTestClient(h, 4)
	h.Register(sub)
	h.Register(other)
	h.Subscribe(sub, "device:a")
	h.Subscribe(other, "device:b")
	waitForRoom(t, h, "device:a", 1)

	h.Broadcast("sensor_data", "device:a", "x")

	select {
	case <-sub.send:
	case <-time.After(time.Second):
		t.Fatal("subscriber of device:a should have received the message")
	}
	select {
	case <-other.send:
		t.Fatal("subscriber of device:b should NOT have received the message")
	case <-time.After(100 * time.Millisecond):
	}
}

func TestHub_UnsubscribeStopsDelivery(t *testing.T) {
	h := startHub(t)

	c := newTestClient(h, 4)
	h.Register(c)
	h.Subscribe(c, "group:g1")
	waitForRoom(t, h, "group:g1", 1)
	h.Unsubscribe(c, "group:g1")
	waitForRoom(t, h, "group:g1", 0)

	h.Broadcast("sensor_data", "group:g1", "x")
	select {
	case <-c.send:
		t.Fatal("unsubscribed client should not receive messages")
	case <-time.After(100 * time.Millisecond):
	}
}

func TestHub_SlowClientIsDropped(t *testing.T) {
	h := startHub(t)

	// Buffer of 1: the second broadcast cannot be buffered and triggers a drop.
	c := newTestClient(h, 1)
	h.Register(c)
	h.Subscribe(c, "device:x")
	waitForRoom(t, h, "device:x", 1)

	// Do not drain c.send. First message fills the buffer; second overflows.
	h.Broadcast("sensor_data", "device:x", "1")
	h.Broadcast("sensor_data", "device:x", "2")

	// The slow client should have been removed from the room.
	waitForRoom(t, h, "device:x", 0)
}

// waitForRoom polls the hub's room membership count by issuing a probe through
// the run loop. Since hub state is only safe to read on its goroutine, we infer
// membership indirectly via a synchronisation broadcast/subscribe round trip.
func waitForRoom(t *testing.T, h *Hub, room string, want int) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		got := h.roomSize(room)
		if got == want {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("room %q size did not reach %d in time (got %d)", room, want, h.roomSize(room))
}
