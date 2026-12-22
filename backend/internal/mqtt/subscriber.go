package mqtt

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync/atomic"
	"time"

	"github.com/Knos01/kronos/backend/internal/domain"
	paho "github.com/eclipse/paho.mqtt.golang"
)

// DefaultClientID is the backend's fixed client ID (AD-017). The broker keys
// the persistent session on it, so it must stay the same across restarts.
const DefaultClientID = "kronos-backend"

// atLeastOnce is QoS 1, the level of every Kronos topic.
const atLeastOnce = 1

// connectTimeout bounds the first connection and subscription at start-up.
const connectTimeout = 10 * time.Second

// handleTimeout bounds the work for one event, such as the database calls.
const handleTimeout = 10 * time.Second

// Config says how to reach the broker. Username and Password may be empty
// for a broker without logins.
type Config struct {
	BrokerURL string // for example tcp://localhost:1883
	ClientID  string // DefaultClientID when empty
	Username  string
	Password  string
	// OnReconnect, if not nil, is called after each reconnect, once the
	// renewal of the subscription has been tried (a failure is logged); not
	// after the first connect. Paho calls it on a new goroutine for each
	// connection; it must not block.
	OnReconnect func()
}

// HandleFunc processes one done or undo event, given its topic.
type HandleFunc func(ctx context.Context, topic string)

// Subscriber receives done and undo events from the broker.
type Subscriber struct {
	client paho.Client
}

// Start connects to the broker and subscribes to the done and undo events of
// every task. Events are handled one at a time in arrival order, which also
// serializes the completions of each task.
//
// The session is persistent: while the backend is offline the broker queues
// QoS 1 events, and delivers them in order when it reconnects.
//
// ctx must outlive the subscriber: each event is handled with a context
// derived from it, so cancelling ctx makes all later handling fail. Pass a
// context that is not cancelled before Close returns, such as
// context.WithoutCancel of the backend's context, never a start-up timeout.
func Start(ctx context.Context, config Config, handle HandleFunc, logger *slog.Logger) (*Subscriber, error) {
	onMessage := func(_ paho.Client, message paho.Message) {
		if message.Retained() {
			// An event is never a state: a retained one would be applied
			// again on every reconnect.
			event := "done_event_rejected"
			if strings.HasSuffix(message.Topic(), undoSuffix) {
				event = "undo_event_rejected"
			}
			logger.Warn(event, "reason", "retained", "topic", message.Topic())
			return
		}
		handleCtx, cancel := context.WithTimeout(ctx, handleTimeout)
		defer cancel()
		handle(handleCtx, message.Topic())
	}

	clientID := config.ClientID
	if clientID == "" {
		clientID = DefaultClientID
	}
	subscribed := make(chan error, 1)
	// Paho runs the connect handler on a new goroutine for each connection.
	var connected atomic.Bool
	options := paho.NewClientOptions().
		AddBroker(config.BrokerURL).
		SetClientID(clientID).
		SetUsername(config.Username).
		SetPassword(config.Password).
		SetProtocolVersion(4). // MQTT 3.1.1
		SetCleanSession(false).
		SetOrderMatters(true).
		SetAutoReconnect(true).
		// Events queued in the session can arrive before the subscription
		// below is renewed; they have no route yet and come here.
		SetDefaultPublishHandler(onMessage).
		SetOnConnectHandler(func(client paho.Client) {
			token := client.SubscribeMultiple(map[string]byte{DoneTopicFilter: atLeastOnce, UndoTopicFilter: atLeastOnce}, onMessage)
			token.Wait()
			if err := token.Error(); err != nil {
				logger.Error("mqtt_subscribe_failed", "error", err)
			} else {
				logger.Info("mqtt_connected")
			}
			if connected.Swap(true) && config.OnReconnect != nil {
				config.OnReconnect()
			}
			// Only the first connection waits for this; reconnects drop it.
			select {
			case subscribed <- token.Error():
			default:
			}
		}).
		SetConnectionLostHandler(func(_ paho.Client, err error) {
			logger.Warn("mqtt_connection_lost", "error", err)
		})

	client := paho.NewClient(options)
	token := client.Connect()
	if !token.WaitTimeout(connectTimeout) {
		client.Disconnect(0)
		return nil, errors.New("connect to the MQTT broker: timed out")
	}
	if err := token.Error(); err != nil {
		return nil, fmt.Errorf("connect to the MQTT broker: %w", err)
	}

	select {
	case err := <-subscribed:
		if err != nil {
			client.Disconnect(0)
			return nil, fmt.Errorf("subscribe to done and undo events: %w", err)
		}
	case <-time.After(connectTimeout):
		client.Disconnect(0)
		return nil, errors.New("subscribe to done and undo events: timed out")
	}
	return &Subscriber{client: client}, nil
}

// Close disconnects without unsubscribing, so the broker keeps the session
// and queues the events that arrive until the next start.
func (s *Subscriber) Close() {
	const quiesceMillis = 250 // time to finish the work in progress
	s.client.Disconnect(quiesceMillis)
}

// publishTimeout bounds the wait for the broker's acknowledgement of a state.
const publishTimeout = 10 * time.Second

// PublishState publishes the task's state on home/task/{id}/state, retained
// and with QoS 1, so a panel that connects later still gets it. It waits for
// the broker's acknowledgement.
func (s *Subscriber) PublishState(taskID string, state domain.TaskState) error {
	return s.publishRetained(taskID, []byte(state))
}

// ClearState removes the task's retained state from the broker by publishing
// an empty retained payload, so panels show the task as unknown (OD-033). It
// waits for the broker's acknowledgement.
func (s *Subscriber) ClearState(taskID string) error {
	return s.publishRetained(taskID, []byte{})
}

func (s *Subscriber) publishRetained(taskID string, payload []byte) error {
	topic := "home/task/" + taskID + "/state"
	token := s.client.Publish(topic, atLeastOnce, true, payload)
	if !token.WaitTimeout(publishTimeout) {
		return fmt.Errorf("publish %s: timed out", topic)
	}
	if err := token.Error(); err != nil {
		return fmt.Errorf("publish %s: %w", topic, err)
	}
	return nil
}
