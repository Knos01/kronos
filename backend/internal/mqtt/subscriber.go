package mqtt

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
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

	startTimeout time.Duration // connectTimeout when zero; shorter in tests
}

// HandleFunc processes one done or undo event, given its topic.
type HandleFunc func(ctx context.Context, topic string)

// Subscriber receives done and undo events from the broker.
type Subscriber struct {
	client paho.Client
	logger *slog.Logger

	statusMu sync.Mutex // orders online before offline
	closing  bool       // set by Close; online is never published after it
}

// Start connects to the broker and subscribes to the done and undo events of
// every task. Events are handled one at a time in arrival order, which also
// serializes the completions of each task.
//
// The session is persistent: while the backend is offline the broker queues
// QoS 1 events, and delivers them in order when it reconnects.
//
// While connected and subscribed, the backend is online on BackendStatusTopic;
// the broker says offline for it when the connection breaks (OD-029).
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
	startTimeout := config.startTimeout
	if startTimeout == 0 {
		startTimeout = connectTimeout
	}
	subscriber := &Subscriber{logger: logger}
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
		SetWill(BackendStatusTopic, statusOffline, atLeastOnce, true).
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
				// Only now: a backend that gets no events is not online.
				subscriber.sayOnline(client)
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
	subscriber.client = client
	token := client.Connect()
	if !token.WaitTimeout(startTimeout) {
		subscriber.Close()
		return nil, errors.New("connect to the MQTT broker: timed out")
	}
	if err := token.Error(); err != nil {
		return nil, fmt.Errorf("connect to the MQTT broker: %w", err)
	}

	select {
	case err := <-subscribed:
		if err != nil {
			subscriber.Close()
			return nil, fmt.Errorf("subscribe to done and undo events: %w", err)
		}
	case <-time.After(startTimeout):
		subscriber.Close()
		return nil, errors.New("subscribe to done and undo events: timed out")
	}
	return subscriber, nil
}

// Close says that the backend is offline and disconnects without
// unsubscribing, so the broker keeps the session and queues the events that
// arrive until the next start.
func (s *Subscriber) Close() {
	s.sayOffline()
	const quiesceMillis = 250 // time to finish the work in progress
	s.client.Disconnect(quiesceMillis)
}

// sayOnline publishes online, unless Close has begun: the subscription can
// succeed while the backend is already stopping.
func (s *Subscriber) sayOnline(client paho.Client) {
	s.statusMu.Lock()
	if s.closing {
		s.statusMu.Unlock()
		return
	}
	token := client.Publish(BackendStatusTopic, atLeastOnce, true, statusOnline)
	s.statusMu.Unlock() // the wait below must not delay Close
	if err := waitForPublish(token, BackendStatusTopic, publishTimeout); err != nil {
		s.logger.Error("backend_status_failed", "status", statusOnline, "error", err)
	}
}

// sayOffline publishes offline as the last status. The broker drops the last
// will on a clean disconnect. Without a connection it has sent the will, or
// will when it notices.
func (s *Subscriber) sayOffline() {
	s.statusMu.Lock()
	s.closing = true
	s.statusMu.Unlock()
	if !s.client.IsConnectionOpen() {
		return
	}
	if err := publishRetained(s.client, BackendStatusTopic, []byte(statusOffline), closeTimeout); err != nil {
		s.logger.Warn("backend_status_failed", "status", statusOffline, "error", err)
	}
}

// publishTimeout bounds the wait for the broker's acknowledgement of a
// retained message.
const publishTimeout = 10 * time.Second

// closeTimeout is the same bound at shutdown, which must not take long.
const closeTimeout = 2 * time.Second

// PublishState publishes the task's state on home/task/{id}/state, retained
// and with QoS 1, so a panel that connects later still gets it. It waits for
// the broker's acknowledgement.
func (s *Subscriber) PublishState(taskID string, state domain.TaskState) error {
	return publishRetained(s.client, stateTopic(taskID), []byte(state), publishTimeout)
}

// ClearState removes the task's retained state from the broker by publishing
// an empty retained payload, so panels show the task as unknown (OD-033). It
// waits for the broker's acknowledgement.
func (s *Subscriber) ClearState(taskID string) error {
	return publishRetained(s.client, stateTopic(taskID), []byte{}, publishTimeout)
}

func publishRetained(client paho.Client, topic string, payload []byte, timeout time.Duration) error {
	return waitForPublish(client.Publish(topic, atLeastOnce, true, payload), topic, timeout)
}

func waitForPublish(token paho.Token, topic string, timeout time.Duration) error {
	if !token.WaitTimeout(timeout) {
		return fmt.Errorf("publish %s: timed out", topic)
	}
	if err := token.Error(); err != nil {
		return fmt.Errorf("publish %s: %w", topic, err)
	}
	return nil
}

// Connected reports whether the connection to the broker is open now.
func (s *Subscriber) Connected() bool { return s.client.IsConnectionOpen() }
