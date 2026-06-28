package handler

import (
	"github.com/kangana1024/showkhun-workshop/backend/internal/ws"

	"github.com/gofiber/contrib/websocket"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

// WSHandler upgrades HTTP connections to WebSocket and attaches them to the hub.
type WSHandler struct {
	hub *ws.Hub
	log *zap.Logger
}

// NewWSHandler constructs a WSHandler bound to the given hub.
func NewWSHandler(hub *ws.Hub, log *zap.Logger) *WSHandler {
	return &WSHandler{hub: hub, log: log}
}

// Register mounts the WebSocket route. The upgrade guard runs first and rejects
// non-WebSocket requests with 426 so the route is not abused as plain HTTP.
func (h *WSHandler) Register(r fiber.Router) {
	r.Use("/ws", func(c *fiber.Ctx) error {
		if websocket.IsWebSocketUpgrade(c) {
			return c.Next()
		}
		return fiber.ErrUpgradeRequired
	})
	r.Get("/ws", websocket.New(h.serve))
}

// serve is the per-connection handler. The contrib middleware runs it in its own
// goroutine; we start the write pump in a second goroutine and block on the read
// pump so the connection (and the goroutines) are cleaned up together.
func (h *WSHandler) serve(conn *websocket.Conn) {
	client := ws.NewClient(h.hub, conn, h.log)
	h.hub.Register(client)

	go client.WritePump()
	client.ReadPump()
}
