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

// expectStatusChange waits for want after previous. It skips repeats of
// previous: with QoS 1 a message can come twice. Paho sends again what the
// broker has not acknowledged yet right after connecting, while the connect
// handler already publishes online.
func expectStatusChange(t *testing.T, received <-chan paho.Message, previous, want string) {
	t.Helper()
	deadline := time.After(10 * time.Second)
	for {
		select {
		case m := <-received:
			got := string(m.Payload())
			if m.Qos() != 1 || (got != want && got != previous) {
				t.Fatalf("status = %q with QoS %d, want %q with QoS 1", got, m.Qos(), want)
			}
			if got == want {
				return
			}
		case <-deadline:
			t.Fatalf("no status %q within 10 s", want)
		}
	}
}

// expectDisconnected waits until the subscriber notices a broken connection.
// The broker can announce it first.
func expectDisconnected(t *testing.T, subscriber *Subscriber) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for subscriber.Connected() {
		if time.Now().After(deadline) {
			t.Fatal("Connected = true 5 s after the connection broke")
		}
		time.Sleep(time.Millisecond)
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
	expectStatusChange(t, panel, "online", "offline")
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
	if !subscriber.Connected() {
		t.Error("Connected = false with an open connection")
	}

	link.cut()
	expectStatusChange(t, panel, "online", "offline")
	expectDisconnected(t, subscriber)
	expectRetainedStatus(t, "offline")

	link.restore()
	expectStatusChange(t, panel, "offline", "online")
	expectRetainedStatus(t, "online")
}

// The first bytes of two MQTT packets, on which a link can hold.
const (
	subscribePacket = 0x82
	subackPacket    = 0x90
)

func TestStatusIsNotOnlineBeforeTheSubscription(t *testing.T) {
	clearStatus(t)
	t.Cleanup(func() { clearStatus(t) })
	panel := watchStatus(t)
	link := newLink(t)
	release := link.holdAt(subscribePacket)
	started := make(chan *Subscriber, 1)
	go func() {
		config := Config{BrokerURL: "tcp://" + link.address(), ClientID: newClientID("order")}
		subscriber, err := Start(context.Background(), config, func(context.Context, string) {}, slog.New(slog.NewJSONHandler(io.Discard, nil)))
		if err != nil {
			t.Errorf("Start: %v", err)
		}
		started <- subscriber
	}()

	select {
	case m := <-panel:
		t.Errorf("status = %q before the broker got the subscription", m.Payload())
	case <-time.After(time.Second):
	}
	release()
	if subscriber := <-started; subscriber != nil {
		defer subscriber.Close()
		expectStatus(t, panel, "online")
	}
}

// A start that gives up says offline and disconnects. The answer to its
// subscription can still arrive in between, and must not bring online back:
// after a clean disconnect no last will would correct it.
func TestStatusStaysOfflineWhenTheSubscriptionSucceedsTooLate(t *testing.T) {
	clearStatus(t)
	t.Cleanup(func() { clearStatus(t) })
	link := newLink(t)
	release := link.holdAt(subackPacket)
	const startTimeout = 500 * time.Millisecond
	time.AfterFunc(startTimeout+300*time.Millisecond, release)
	config := Config{BrokerURL: "tcp://" + link.address(), ClientID: newClientID("late"), startTimeout: startTimeout}

	if _, err := Start(context.Background(), config, func(context.Context, string) {}, slog.New(slog.NewJSONHandler(io.Discard, nil))); err == nil {
		t.Fatal("Start succeeded, want a timeout")
	}

	expectRetainedStatus(t, "offline")
}

// link is a TCP relay to the test broker that can be cut like a cable, or
// hold the traffic of one direction.
type link struct {
	listener net.Listener
	mu       sync.Mutex
	broken   bool
	open     []net.Conn
	hold     byte // 0 holds nothing
	released chan struct{}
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
	go forward(broker, client, l.hold, l.released)
	go forward(client, broker, l.hold, l.released)
}

// holdAt makes later connections stop at the first packet that starts with
// packet, in its direction, until the returned function is called.
func (l *link) holdAt(packet byte) (release func()) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.hold, l.released = packet, make(chan struct{})
	return sync.OnceFunc(func() { close(l.released) })
}

// forward copies from source to destination. While a connection is being set
// up each side waits for the other's answer, so a read starts with a packet.
func forward(destination, source net.Conn, hold byte, released <-chan struct{}) {
	buffer := make([]byte, 4096)
	for {
		n, err := source.Read(buffer)
		if err != nil {
			return
		}
		held := hold != 0 && buffer[0] == hold
		if held {
			<-released
		}
		if _, err := destination.Write(buffer[:n]); err != nil {
			return
		}
		if held {
			time.Sleep(200 * time.Millisecond) // lets the receiver act on it first
		}
	}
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
