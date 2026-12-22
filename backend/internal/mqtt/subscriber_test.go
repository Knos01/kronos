package mqtt

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Knos01/kronos/backend/internal/domain"
	paho "github.com/eclipse/paho.mqtt.golang"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

// testBrokerURL points at one real Mosquitto shared by the tests in this
// package (OD-013: integration claims need the real broker).
var testBrokerURL string

// testBrokerConfig opens the broker without logins: the tests check MQTT
// behaviour, and the users and ACLs of infra/mosquitto are not under test here.
const testBrokerConfig = "listener 1883\nallow_anonymous true\n"

// TestMain starts Mosquitto 2.0.22, the version in infra/compose.yaml.
// It needs Docker; without it the tests fail rather than skip.
func TestMain(m *testing.M) {
	ctx := context.Background()
	container, err := testcontainers.Run(ctx, "eclipse-mosquitto:2.0.22",
		testcontainers.WithExposedPorts("1883/tcp"),
		testcontainers.WithFiles(testcontainers.ContainerFile{
			Reader:            strings.NewReader(testBrokerConfig),
			ContainerFilePath: "/mosquitto/config/mosquitto.conf",
			FileMode:          0o644,
		}),
		testcontainers.WithWaitStrategy(wait.ForListeningPort("1883/tcp")),
	)
	if err != nil {
		println("start Mosquitto container:", err.Error())
		os.Exit(1)
	}
	testBrokerURL, err = container.PortEndpoint(ctx, "1883/tcp", "tcp")
	if err != nil {
		println("Mosquitto address:", err.Error())
		os.Exit(1)
	}

	code := m.Run()

	if err := testcontainers.TerminateContainer(container); err != nil {
		println("stop Mosquitto container:", err.Error())
	}
	os.Exit(code)
}

// newClientID returns a client ID used by no earlier test or run. The broker
// keeps a persistent session per client ID after its client disconnects, with
// its subscription, so a reused ID would receive messages queued by others.
func newClientID(name string) string {
	return fmt.Sprintf("test-%s-%d", name, time.Now().UnixNano())
}

// startSubscriber starts a subscriber whose handler sends every topic it gets
// to the returned channel.
func startSubscriber(t *testing.T, clientID string) (*Subscriber, <-chan string) {
	t.Helper()
	topics := make(chan string, 10)
	handle := func(_ context.Context, topic string) { topics <- topic }
	config := Config{BrokerURL: testBrokerURL, ClientID: clientID}
	subscriber, err := Start(context.Background(), config, handle, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	return subscriber, topics
}

// publishAsPanel publishes a done event like the panel firmware: QoS 1, not
// retained, and an empty payload.
func publishAsPanel(t *testing.T, topic string) {
	t.Helper()
	publish(t, topic, false, "")
}

// publish sends one QoS 1 message from a separate client. A retained message
// needs a payload: an empty retained payload clears the topic instead.
func publish(t *testing.T, topic string, retained bool, payload string) {
	t.Helper()
	panel := paho.NewClient(paho.NewClientOptions().AddBroker(testBrokerURL).SetClientID("test-panel"))
	if token := panel.Connect(); !token.WaitTimeout(5*time.Second) || token.Error() != nil {
		t.Fatalf("panel connect: %v", token.Error())
	}
	defer panel.Disconnect(250)
	if token := panel.Publish(topic, 1, retained, []byte(payload)); !token.WaitTimeout(5*time.Second) || token.Error() != nil {
		t.Fatalf("panel publish %s: %v", topic, token.Error())
	}
}

func expectTopic(t *testing.T, topics <-chan string, want string) {
	t.Helper()
	select {
	case got := <-topics:
		if got != want {
			t.Errorf("handled topic %q, want %q", got, want)
		}
	case <-time.After(5 * time.Second):
		t.Fatalf("no done event within 5 s, want %q", want)
	}
}

func TestSubscriberHandsADoneEventToTheHandler(t *testing.T) {
	subscriber, topics := startSubscriber(t, newClientID("done"))
	defer subscriber.Close()

	publishAsPanel(t, "home/task/fountain/done")

	expectTopic(t, topics, "home/task/fountain/done")
}

// TestSubscriberGetsDoneEventsQueuedWhileItWasOffline is the contract's
// "backend offline" case: with a persistent session and QoS 1 the broker
// keeps the done events and delivers them when the backend is back.
func TestSubscriberGetsDoneEventsQueuedWhileItWasOffline(t *testing.T) {
	clientID := newClientID("restart")
	first, _ := startSubscriber(t, clientID)
	first.Close()

	publishAsPanel(t, "home/task/trash/done")

	restarted, topics := startSubscriber(t, clientID)
	defer restarted.Close()
	expectTopic(t, topics, "home/task/trash/done")
}

// TestSubscriberIgnoresARetainedDone checks that a done published as
// retained by mistake does not complete the task again on every reconnect.
func TestSubscriberIgnoresARetainedDone(t *testing.T) {
	publish(t, "home/task/retained-by-mistake/done", true, "pressed")
	t.Cleanup(func() { publish(t, "home/task/retained-by-mistake/done", true, "") })

	subscriber, topics := startSubscriber(t, newClientID("retained"))
	defer subscriber.Close()
	publishAsPanel(t, "home/task/fountain/done")

	// The broker sends the retained message first, so if it were handled it
	// would arrive before this one.
	expectTopic(t, topics, "home/task/fountain/done")
}

// TestPublishStateIsRetainedForLaterSubscribers is the contract's reconnect
// case: a panel that subscribes after the publish still gets the state.
func TestPublishStateIsRetainedForLaterSubscribers(t *testing.T) {
	subscriber, _ := startSubscriber(t, newClientID("publish"))
	defer subscriber.Close()
	t.Cleanup(func() { publish(t, "home/task/publish-test/state", true, "") })

	if err := subscriber.PublishState("publish-test", domain.DueSoon); err != nil {
		t.Fatalf("PublishState: %v", err)
	}

	received := make(chan paho.Message, 1)
	panel := paho.NewClient(paho.NewClientOptions().AddBroker(testBrokerURL).SetClientID(newClientID("panel")))
	if token := panel.Connect(); !token.WaitTimeout(5*time.Second) || token.Error() != nil {
		t.Fatalf("panel connect: %v", token.Error())
	}
	defer panel.Disconnect(250)
	token := panel.Subscribe("home/task/publish-test/state", 1, func(_ paho.Client, m paho.Message) { received <- m })
	if !token.WaitTimeout(5*time.Second) || token.Error() != nil {
		t.Fatalf("panel subscribe: %v", token.Error())
	}

	select {
	case m := <-received:
		if string(m.Payload()) != "due_soon" || !m.Retained() || m.Qos() != 1 {
			t.Errorf("got payload %q, retained %v, QoS %d; want \"due_soon\", retained, QoS 1", m.Payload(), m.Retained(), m.Qos())
		}
	case <-time.After(5 * time.Second):
		t.Fatal("no retained state within 5 s")
	}
}

// TestClearStateRemovesTheRetainedState (OD-033): a panel that is connected
// gets an empty payload, and one that connects later gets nothing.
func TestClearStateRemovesTheRetainedState(t *testing.T) {
	subscriber, _ := startSubscriber(t, newClientID("clear"))
	defer subscriber.Close()
	const topic = "home/task/clear-test/state"
	t.Cleanup(func() { publish(t, topic, true, "") })
	listen := func() chan string {
		received := make(chan string, 10)
		panel := paho.NewClient(paho.NewClientOptions().AddBroker(testBrokerURL).SetClientID(newClientID("panel")))
		if token := panel.Connect(); !token.WaitTimeout(5*time.Second) || token.Error() != nil {
			t.Fatalf("panel connect: %v", token.Error())
		}
		t.Cleanup(func() { panel.Disconnect(250) })
		token := panel.Subscribe(topic, 1, func(_ paho.Client, m paho.Message) { received <- string(m.Payload()) })
		if !token.WaitTimeout(5*time.Second) || token.Error() != nil {
			t.Fatalf("panel subscribe: %v", token.Error())
		}
		return received
	}

	if err := subscriber.PublishState("clear-test", domain.Overdue); err != nil {
		t.Fatalf("PublishState: %v", err)
	}
	connected := listen()
	expectTopic(t, connected, "overdue")
	if err := subscriber.ClearState("clear-test"); err != nil {
		t.Fatalf("ClearState: %v", err)
	}
	expectTopic(t, connected, "")
	select {
	case payload := <-listen():
		t.Errorf("a new panel got %q, want nothing", payload)
	case <-time.After(500 * time.Millisecond):
	}
}

// TestSubscriberReportsAReconnectButNotTheFirstConnect: another client that
// takes over the client ID makes the broker drop the subscriber, which then
// reconnects on its own. Only that reconnect is reported.
func TestSubscriberReportsAReconnectButNotTheFirstConnect(t *testing.T) {
	clientID := newClientID("reconnect")
	reconnects := make(chan struct{}, 10)
	config := Config{BrokerURL: testBrokerURL, ClientID: clientID, OnReconnect: func() { reconnects <- struct{}{} }}
	subscriber, err := Start(context.Background(), config, func(context.Context, string) {}, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	defer subscriber.Close()
	select {
	case <-reconnects:
		t.Fatal("the first connect was reported as a reconnect")
	case <-time.After(500 * time.Millisecond):
	}

	intruder := paho.NewClient(paho.NewClientOptions().AddBroker(testBrokerURL).SetClientID(clientID).SetCleanSession(false))
	if token := intruder.Connect(); !token.WaitTimeout(5*time.Second) || token.Error() != nil {
		t.Fatalf("intruder connect: %v", token.Error())
	}
	intruder.Disconnect(0)

	select {
	case <-reconnects:
	case <-time.After(15 * time.Second):
		t.Fatal("no reconnect reported within 15 s")
	}
}
