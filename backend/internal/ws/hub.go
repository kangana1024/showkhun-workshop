// Package ws implements a WebSocket hub for fanning out live sensor data to
// subscribed clients. Clients join "rooms" (e.g. a specific device or device
// group); a message broadcast to a room is delivered to every client subscribed
// to it. The hub runs a single goroutine that owns all shared state, so the
// per-client maps need no locking on the hot path.
package ws

import (
	"encoding/json"

	"go.uber.org/zap"
)

// Message is the envelope broadcast to clients. Type discriminates the payload
// (e.g. "sensor_data"); Room identifies the originating room.
type Message struct {
	Type    string `json:"type"`
	Room    string `json:"room"`
	Payload any    `json:"payload"`
}

// envelope is a pre-serialised broadcast: encoding once and sending the same
// bytes to every subscriber avoids per-client marshalling.
type envelope struct {
	room string
	data []byte
}

// Hub owns the set of connected clients and the room membership index. All
// mutation happens on the run loop goroutine via the register/unregister/
// broadcast channels.
type Hub struct {
	log *zap.Logger

	// rooms maps a room name to the set of clients subscribed to it.
	rooms map[string]map[*Client]struct{}
	// clients is the set of all connected clients.
	clients map[*Client]struct{}

	register   chan *Client
	unregister chan *Client
	broadcast  chan envelope
	// subscribe/unsubscribe mutate a single client's room membership.
	subscribe   chan subscription
	unsubscribe chan subscription
	// query asks the run loop to report a room's membership count, keeping all
	// state access on a single goroutine.
	query chan roomQuery
	done  chan struct{}
}

type subscription struct {
	client *Client
	room   string
}

type roomQuery struct {
	room  string
	reply chan int
}

// NewHub constructs a Hub. Call Run (typically in a goroutine) to start it.
func NewHub(log *zap.Logger) *Hub {
	return &Hub{
		log:         log,
		rooms:       make(map[string]map[*Client]struct{}),
		clients:     make(map[*Client]struct{}),
		register:    make(chan *Client),
		unregister:  make(chan *Client),
		broadcast:   make(chan envelope, 256),
		subscribe:   make(chan subscription),
		unsubscribe: make(chan subscription),
		query:       make(chan roomQuery),
		done:        make(chan struct{}),
	}
}

// Run is the hub's event loop. It returns when Stop is called.
func (h *Hub) Run() {
	for {
		select {
		case c := <-h.register:
			h.clients[c] = struct{}{}

		case c := <-h.unregister:
			h.removeClient(c)

		case s := <-h.subscribe:
			room := h.rooms[s.room]
			if room == nil {
				room = make(map[*Client]struct{})
				h.rooms[s.room] = room
			}
			room[s.client] = struct{}{}
			s.client.rooms[s.room] = struct{}{}

		case s := <-h.unsubscribe:
			h.leaveRoom(s.client, s.room)

		case env := <-h.broadcast:
			for c := range h.rooms[env.room] {
				h.deliver(c, env.data)
			}

		case q := <-h.query:
			q.reply <- len(h.rooms[q.room])

		case <-h.done:
			for c := range h.clients {
				close(c.send)
			}
			return
		}
	}
}

// Stop terminates the run loop and closes all client send channels.
func (h *Hub) Stop() {
	select {
	case <-h.done:
		// already stopped
	default:
		close(h.done)
	}
}

// deliver pushes data to a client's send buffer. A client whose buffer is full
// is treated as too slow and is disconnected to protect the hub — back-pressure
// from one slow consumer must not stall fan-out to everyone else.
func (h *Hub) deliver(c *Client, data []byte) {
	select {
	case c.send <- data:
	default:
		h.log.Warn("dropping slow websocket client", zap.String("remote", c.remote))
		h.removeClient(c)
		close(c.send)
	}
}

// removeClient detaches a client from all rooms and the client set. It is
// idempotent.
func (h *Hub) removeClient(c *Client) {
	if _, ok := h.clients[c]; !ok {
		return
	}
	for room := range c.rooms {
		h.leaveRoom(c, room)
	}
	delete(h.clients, c)
}

// leaveRoom removes a client from a single room, pruning empty rooms.
func (h *Hub) leaveRoom(c *Client, room string) {
	if members, ok := h.rooms[room]; ok {
		delete(members, c)
		if len(members) == 0 {
			delete(h.rooms, room)
		}
	}
	delete(c.rooms, room)
}

// Register adds a client to the hub. Safe to call from any goroutine.
func (h *Hub) Register(c *Client) { h.register <- c }

// Unregister removes a client from the hub. Safe to call from any goroutine.
func (h *Hub) Unregister(c *Client) {
	// Non-blocking against a stopped hub.
	select {
	case h.unregister <- c:
	case <-h.done:
	}
}

// Subscribe joins a client to a room.
func (h *Hub) Subscribe(c *Client, room string) {
	select {
	case h.subscribe <- subscription{client: c, room: room}:
	case <-h.done:
	}
}

// Unsubscribe removes a client from a room.
func (h *Hub) Unsubscribe(c *Client, room string) {
	select {
	case h.unsubscribe <- subscription{client: c, room: room}:
	case <-h.done:
	}
}

// Broadcast serialises msg once and delivers it to every client in msg.Room. It
// implements the service-layer broadcaster contract and is safe for concurrent
// use. A full broadcast buffer drops the message rather than blocking the
// caller (e.g. the ingestion path).
func (h *Hub) Broadcast(msgType, room string, payload any) {
	data, err := json.Marshal(Message{Type: msgType, Room: room, Payload: payload})
	if err != nil {
		h.log.Error("marshal broadcast message", zap.Error(err))
		return
	}
	select {
	case h.broadcast <- envelope{room: room, data: data}:
	case <-h.done:
	default:
		h.log.Warn("broadcast buffer full; dropping message", zap.String("room", room))
	}
}

// roomSize returns the number of clients subscribed to room. It is answered on
// the run loop, so it is safe to call from other goroutines (used in tests and
// available for diagnostics). It returns 0 if the hub has stopped.
func (h *Hub) roomSize(room string) int {
	reply := make(chan int, 1)
	select {
	case h.query <- roomQuery{room: room, reply: reply}:
		return <-reply
	case <-h.done:
		return 0
	}
}
