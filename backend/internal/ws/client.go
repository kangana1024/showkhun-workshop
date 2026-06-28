package ws

import (
	"encoding/json"
	"time"

	"github.com/gofiber/contrib/websocket"
	"go.uber.org/zap"
)

// Timing constants for the heartbeat. writeWait bounds a single write; pongWait
// is how long we tolerate silence before assuming the peer is gone; pingPeriod
// must be shorter than pongWait so a ping is always in flight before the
// deadline.
const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = (pongWait * 9) / 10
	maxMessageSize = 4 * 1024 // inbound control messages are tiny
	sendBuffer     = 64
)

// roomPrefixes for the rooms a client may subscribe to. Subscriptions are
// constrained to these prefixes so a client cannot join arbitrary internal
// rooms.
const (
	roomDevicePrefix = "device:"
	roomGroupPrefix  = "group:"
)

// Client represents a single WebSocket connection and its room memberships.
type Client struct {
	hub    *Hub
	conn   *websocket.Conn
	log    *zap.Logger
	remote string

	// send is the per-client outbound buffer; the write pump drains it.
	send chan []byte
	// rooms is the set of rooms this client is subscribed to. It is only mutated
	// on the hub goroutine, so it needs no locking.
	rooms map[string]struct{}
}

// NewClient wraps a websocket connection in a Client bound to hub.
func NewClient(hub *Hub, conn *websocket.Conn, log *zap.Logger) *Client {
	return &Client{
		hub:    hub,
		conn:   conn,
		log:    log,
		remote: conn.RemoteAddr().String(),
		send:   make(chan []byte, sendBuffer),
		rooms:  make(map[string]struct{}),
	}
}

// clientCommand is the inbound control message a client sends to manage its
// subscriptions.
type clientCommand struct {
	Action string `json:"action"` // "subscribe" | "unsubscribe"
	Room   string `json:"room"`   // e.g. "device:sensor-001" or "group:<id>"
}

// ReadPump reads control messages from the connection, applying subscribe/
// unsubscribe commands and servicing pong heartbeats. It runs until the
// connection errors or closes, then unregisters the client. It must run in its
// own goroutine.
func (c *Client) ReadPump() {
	defer func() {
		c.hub.Unregister(c)
		_ = c.conn.Close()
	}()

	c.conn.SetReadLimit(maxMessageSize)
	_ = c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		return c.conn.SetReadDeadline(time.Now().Add(pongWait))
	})

	for {
		_, data, err := c.conn.ReadMessage()
		if err != nil {
			return
		}
		var cmd clientCommand
		if err := json.Unmarshal(data, &cmd); err != nil {
			c.sendError("invalid command: not valid JSON")
			continue
		}
		c.handleCommand(cmd)
	}
}

// handleCommand applies a subscribe/unsubscribe command after validating the
// room name against the allowed prefixes.
func (c *Client) handleCommand(cmd clientCommand) {
	if !validRoom(cmd.Room) {
		c.sendError("invalid room: must start with device: or group:")
		return
	}
	switch cmd.Action {
	case "subscribe":
		c.hub.Subscribe(c, cmd.Room)
	case "unsubscribe":
		c.hub.Unsubscribe(c, cmd.Room)
	default:
		c.sendError("unknown action: " + cmd.Action)
	}
}

// WritePump drains the send buffer to the connection and emits periodic pings.
// It runs until the send channel is closed (by the hub) or a write fails. It
// must run in its own goroutine.
func (c *Client) WritePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		_ = c.conn.Close()
	}()

	for {
		select {
		case data, ok := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				// Hub closed the channel; send a clean close frame.
				_ = c.conn.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""))
				return
			}
			if err := c.conn.WriteMessage(websocket.TextMessage, data); err != nil {
				return
			}

		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// sendError best-effort delivers an error message to the client without
// blocking; if the buffer is full the message is dropped.
func (c *Client) sendError(message string) {
	data, err := json.Marshal(Message{Type: "error", Payload: message})
	if err != nil {
		return
	}
	select {
	case c.send <- data:
	default:
	}
}

// validRoom reports whether room is a name a client is permitted to join.
func validRoom(room string) bool {
	if len(room) <= len(roomDevicePrefix) {
		return false
	}
	return hasPrefix(room, roomDevicePrefix) || hasPrefix(room, roomGroupPrefix)
}

func hasPrefix(s, prefix string) bool {
	return len(s) >= len(prefix) && s[:len(prefix)] == prefix
}

// DeviceRoom returns the room name for a device's live data.
func DeviceRoom(deviceID string) string { return roomDevicePrefix + deviceID }

// GroupRoom returns the room name for a device group's live data.
func GroupRoom(groupID string) string { return roomGroupPrefix + groupID }
