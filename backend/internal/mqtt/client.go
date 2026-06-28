// Package mqtt integrates the backend with the MQTT broker. It subscribes to
// device telemetry, feeds it through the same ingestion path used by the REST
// API, and publishes commands back to devices. The client auto-reconnects and
// re-establishes subscriptions on every (re)connect.
package mqtt

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/kangana1024/showkhun-workshop/backend/internal/config"

	paho "github.com/eclipse/paho.mqtt.golang"
	"go.uber.org/zap"
)

// telemetryTopicFilter is the wildcard the backend subscribes to. The single
// level wildcard (+) captures the device id segment.
const telemetryTopicFilter = "devices/+/telemetry"

// commandTopicTemplate is the topic a command for a given device is published
// to. %s is replaced with the device id.
const commandTopicTemplate = "devices/%s/command"

// MessageProcessor handles a decoded telemetry message for a device. It is the
// seam to the ingestion service and is mockable in tests.
type MessageProcessor interface {
	HandleTelemetry(ctx context.Context, deviceID string, payload []byte) error
}

// Client wraps a Paho MQTT client with the platform's connection policy and
// telemetry subscription.
type Client struct {
	client    paho.Client
	cfg       config.MQTTConfig
	log       *zap.Logger
	processor MessageProcessor
}

// New constructs an MQTT Client. It does not connect; call Connect to dial the
// broker and establish subscriptions.
func New(cfg config.MQTTConfig, log *zap.Logger, processor MessageProcessor) *Client {
	c := &Client{cfg: cfg, log: log, processor: processor}

	opts := paho.NewClientOptions().
		AddBroker(cfg.BrokerURL).
		SetClientID(cfg.ClientID).
		SetCleanSession(true).
		SetOrderMatters(false).
		SetKeepAlive(cfg.KeepAlive).
		SetConnectTimeout(cfg.ConnectTimeout).
		SetWriteTimeout(cfg.PublishTimeout).
		// Auto-reconnect with a bounded backoff, and keep retrying the initial
		// connect so a broker that is briefly unavailable at boot is tolerated.
		SetAutoReconnect(true).
		SetMaxReconnectInterval(cfg.MaxReconnectInterval).
		SetConnectRetry(true).
		SetConnectRetryInterval(5 * time.Second).
		SetOnConnectHandler(c.onConnect).
		SetConnectionLostHandler(c.onConnectionLost)

	if cfg.Username != "" {
		opts.SetUsername(cfg.Username)
		opts.SetPassword(cfg.Password)
	}

	c.client = paho.NewClient(opts)
	return c
}

// Connect dials the broker. Subscriptions are (re)established by the OnConnect
// handler, so they survive reconnects automatically.
func (c *Client) Connect() error {
	token := c.client.Connect()
	if !token.WaitTimeout(c.cfg.ConnectTimeout) {
		return fmt.Errorf("mqtt connect: timed out after %s", c.cfg.ConnectTimeout)
	}
	if err := token.Error(); err != nil {
		return fmt.Errorf("mqtt connect: %w", err)
	}
	return nil
}

// onConnect runs on every successful (re)connection and (re)subscribes to the
// telemetry topic filter.
func (c *Client) onConnect(client paho.Client) {
	c.log.Info("mqtt connected", zap.String("broker", c.cfg.BrokerURL))
	token := client.Subscribe(telemetryTopicFilter, c.cfg.QoS, c.handleMessage)
	go func() {
		// Wait off the network goroutine so we never block the Paho loop.
		if token.WaitTimeout(c.cfg.ConnectTimeout); token.Error() != nil {
			c.log.Error("mqtt subscribe failed",
				zap.String("filter", telemetryTopicFilter),
				zap.Error(token.Error()),
			)
			return
		}
		c.log.Info("mqtt subscribed",
			zap.String("filter", telemetryTopicFilter),
			zap.Uint8("qos", c.cfg.QoS),
		)
	}()
}

// onConnectionLost logs the disconnect; Paho's auto-reconnect handles recovery.
func (c *Client) onConnectionLost(_ paho.Client, err error) {
	c.log.Warn("mqtt connection lost; auto-reconnecting", zap.Error(err))
}

// handleMessage decodes the device id from the topic and forwards the payload to
// the processor. It runs on a Paho callback goroutine and must not block long.
func (c *Client) handleMessage(_ paho.Client, msg paho.Message) {
	deviceID, ok := deviceIDFromTelemetryTopic(msg.Topic())
	if !ok {
		c.log.Warn("mqtt message on unexpected topic", zap.String("topic", msg.Topic()))
		return
	}

	// Bound the work triggered by a single message so a stalled datastore cannot
	// pin a broker callback goroutine indefinitely.
	ctx, cancel := context.WithTimeout(context.Background(), c.cfg.PublishTimeout)
	defer cancel()

	if err := c.processor.HandleTelemetry(ctx, deviceID, msg.Payload()); err != nil {
		c.log.Warn("mqtt telemetry rejected",
			zap.String("device_id", deviceID),
			zap.Error(err),
		)
		return
	}
}

// Publish sends a command payload to a specific device's command topic.
func (c *Client) Publish(deviceID string, payload []byte) error {
	if !c.client.IsConnected() {
		return fmt.Errorf("mqtt publish: client not connected")
	}
	topic := fmt.Sprintf(commandTopicTemplate, deviceID)
	token := c.client.Publish(topic, c.cfg.QoS, false, payload)
	if !token.WaitTimeout(c.cfg.PublishTimeout) {
		return fmt.Errorf("mqtt publish: timed out after %s", c.cfg.PublishTimeout)
	}
	if err := token.Error(); err != nil {
		return fmt.Errorf("mqtt publish: %w", err)
	}
	return nil
}

// Disconnect gracefully closes the broker connection, allowing in-flight work a
// short grace period to complete.
func (c *Client) Disconnect() {
	c.client.Disconnect(250)
}

// Ping reports broker connectivity for the health check. It satisfies
// health.Checker.
func (c *Client) Ping(_ context.Context) error {
	if !c.client.IsConnectionOpen() {
		return fmt.Errorf("mqtt: not connected")
	}
	return nil
}

// deviceIDFromTelemetryTopic extracts the device id from a topic of the form
// "devices/{id}/telemetry". It returns false for any other shape.
func deviceIDFromTelemetryTopic(topic string) (string, bool) {
	parts := strings.Split(topic, "/")
	if len(parts) != 3 || parts[0] != "devices" || parts[2] != "telemetry" {
		return "", false
	}
	if parts[1] == "" {
		return "", false
	}
	return parts[1], true
}
