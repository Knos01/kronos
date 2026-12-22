package mqtt

import (
	"context"
	"io"
	"log/slog"
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	paho "github.com/eclipse/paho.mqtt.golang"
)

// backendStatusTopic is written out, because the panel firmware relies on it.
const backendStatusTopic = "home/device/backend/status"

// watchStatus subscribes like the panel and returns the messages it gets on
// the backend's status topic. A message left retained by an earlier test
// comes first.
func watchStatus(t *testing.T) <-chan paho.Message {
	t.Helper()
	received := make(chan paho.Message, 10)
	panel := paho.NewClient(paho.NewClientOptions().AddBroker(testBrokerURL).SetClientID(newClientID("panel")))
	if token := panel.Connect(); !token.WaitTimeout(5*time.Second) || token.Error() != nil {
		t.Fatalf("panel connect: %v", token.Error())
	}
	t.Cleanup(func() { panel.Disconnect(250) })
	token := panel.Subscribe(backendStatusTopic, 1, func(_ paho.Client, m paho.Message) { received <- m })
	if !token.WaitTimeout(5*time.Second) || token.Error() != nil {
		t.Fatalf("panel subscribe: %v", token.Error())
	}
	return received
}

// expectStatus waits for the next status message.
func expectStatus(t *testing.T, received <-chan paho.Message, want string) {
	t.Helper()
	select {
	case m := <-received:
		if string(m.Payload()) != want || m.Qos() != 1 {
			t.Fatalf("status = %q with QoS %d, want %q with QoS 1", m.Payload(), m.Qos(), want)
		}
	case <-time.After(10 * time.Second):
		t.Fatalf("no status within 10 s, want %q", want)
	}
}

// expectRetainedStatus checks what a panel that connects now is told.
func expectRetainedStatus(t *testing.T, want string) {
	t.Helper()
	expectStatus(t, watchStatus(t), want)
}

// clearStatus removes the retained status, so no test sees another's.
func clearStatus(t *testing.T) {
	t.Helper()
	publish(t, backendStatusTopic, true, "")
}

// OD-029: the broker sends the last will only when a connection breaks, so a
// clean stop must say offline itself.
func TestStatusIsOnlineWhileRunningAndOfflineAfterACleanStop(t *testing.T) {
	clearStatus(t)
	t.Cleanup(func() { clearStatus(t) })
	panel := watchStatus(t)

	subscriber, _ := startSubscriber(t, newClientID("status"))
	expectStatus(t, panel, "online")
	expectRetainedStatus(t, "online")

	subscriber.Close()
	expectStatus(t, panel, "offline")
	expectRetainedStatus(t, "offline")
}

// OD-029: a backend that crashes or loses the network cannot say anything, so
// the broker says offline for it. After the reconnect it is online again.
func TestStatusIsOfflineWhenTheConnectionBreaksAndOnlineAfterTheReconnect(t *testing.T) {
	clearStatus(t)
	t.Cleanup(func() { clearStatus(t) })
	panel := watchStatus(t)
	link := newLink(t)
	config := Config{BrokerURL: "tcp://" + link.address(), ClientID: newClientID("will")}
	subscriber, err := Start(context.Background(), config, func(context.Context, string) {}, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	defer subscriber.Close()
	expectStatus(t, panel, "online")

	link.cut()
	expectStatus(t, panel, "offline")
	expectRetainedStatus(t, "offline")

	link.restore()
	expectStatus(t, panel, "online")
	expectRetainedStatus(t, "online")
}

// link is a TCP relay to the test broker that can be cut like a cable.
type link struct {
	listener net.Listener
	mu       sync.Mutex
	broken   bool
	open     []net.Conn
}

func newLink(t *testing.T) *link {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	l := &link{listener: listener}
	t.Cleanup(func() { listener.Close(); l.cut() })
	go func() {
		for {
			client, err := listener.Accept()
			if err != nil {
				return
			}
			l.relay(client)
		}
	}()
	return l
}

func (l *link) address() string { return l.listener.Addr().String() }

// relay connects client to the broker, or drops it while the link is cut.
func (l *link) relay(client net.Conn) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.broken {
		client.Close()
		return
	}
	broker, err := net.Dial("tcp", strings.TrimPrefix(testBrokerURL, "tcp://"))
	if err != nil {
		client.Close()
		return
	}
	l.open = append(l.open, client, broker)
	go func() { _, _ = io.Copy(broker, client) }()
	go func() { _, _ = io.Copy(client, broker) }()
}

func (l *link) cut() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.broken = true
	for _, conn := range l.open {
		conn.Close()
	}
	l.open = nil
}

func (l *link) restore() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.broken = false
}
