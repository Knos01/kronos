package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Knos01/kronos/backend/internal/agenda"
	"github.com/Knos01/kronos/backend/internal/config"
	"github.com/Knos01/kronos/backend/internal/domain"
	"github.com/Knos01/kronos/backend/internal/notify"
	"github.com/Knos01/kronos/backend/internal/store"
	"github.com/Knos01/kronos/backend/internal/telegram"
	paho "github.com/eclipse/paho.mqtt.golang"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

// The real services the end-to-end tests run against (OD-013), in the
// versions of infra/compose.yaml. Without Docker the tests fail, not skip.
var (
	testDatabaseURL string
	testBrokerURL   string
)

func TestMain(m *testing.M) {
	ctx := context.Background()
	database, err := postgres.Run(ctx, "postgres:17.12",
		postgres.WithDatabase("kronos_test"),
		postgres.WithUsername("kronos"),
		postgres.WithPassword("test-only-password"),
		postgres.BasicWaitStrategies(),
	)
	if err != nil {
		println("start PostgreSQL container:", err.Error())
		os.Exit(1)
	}
	testDatabaseURL, err = database.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		println("PostgreSQL connection string:", err.Error())
		os.Exit(1)
	}

	// Anonymous access: the broker users and ACLs are not under test here.
	broker, err := testcontainers.Run(ctx, "eclipse-mosquitto:2.0.22",
		testcontainers.WithExposedPorts("1883/tcp"),
		testcontainers.WithFiles(testcontainers.ContainerFile{
			Reader:            strings.NewReader("listener 1883\nallow_anonymous true\n"),
			ContainerFilePath: "/mosquitto/config/mosquitto.conf",
			FileMode:          0o644,
		}),
		testcontainers.WithWaitStrategy(wait.ForListeningPort("1883/tcp")),
	)
	if err != nil {
		println("start Mosquitto container:", err.Error())
		_ = testcontainers.TerminateContainer(database)
		os.Exit(1)
	}
	testBrokerURL, err = broker.PortEndpoint(ctx, "1883/tcp", "tcp")
	if err != nil {
		println("Mosquitto address:", err.Error())
		_ = testcontainers.TerminateContainer(broker)
		_ = testcontainers.TerminateContainer(database)
		os.Exit(1)
	}

	code := m.Run()

	for _, container := range []testcontainers.Container{broker, database} {
		if err := testcontainers.TerminateContainer(container); err != nil {
			println("stop container:", err.Error())
		}
	}
	os.Exit(code)
}

// logRecorder collects the JSON log lines of a backend running in another
// goroutine.
type logRecorder struct {
	mu     sync.Mutex
	output bytes.Buffer
}

func (r *logRecorder) Write(line []byte) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.output.Write(line)
}

// events returns the event names logged so far, in order.
func (r *logRecorder) events(t *testing.T) []string {
	t.Helper()
	r.mu.Lock()
	defer r.mu.Unlock()
	var names []string
	scanner := bufio.NewScanner(bytes.NewReader(r.output.Bytes()))
	for scanner.Scan() {
		var line struct {
			Msg string `json:"msg"`
		}
		if err := json.Unmarshal(scanner.Bytes(), &line); err != nil {
			t.Fatalf("log line is not JSON: %q: %v", scanner.Text(), err)
		}
		names = append(names, line.Msg)
	}
	return names
}

// waitFor polls until condition holds, and fails the test after 10 seconds.
func waitFor(t *testing.T, what string, condition func() bool) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for !condition() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// writeCalendarFile writes a calendar whose only collection is on the day of
// collection, valid from 30 days before it to 30 days after.
func writeCalendarFile(t *testing.T, collection time.Time) string {
	t.Helper()
	day := func(offset int) string { return collection.AddDate(0, 0, offset).Format("2006-01-02") }
	content := fmt.Sprintf(`
time_zone: Europe/Rome
due_time: "19:00"
valid_from: %s
valid_until: %s
collections:
  collect-paper:
    dates: [%s]
`, day(-30), day(30), day(0))
	path := filepath.Join(t.TempDir(), "calendar.yaml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func writeTasksFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "tasks.yaml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func publishDone(t *testing.T, taskID string) {
	t.Helper()
	publishEvent(t, taskID, "done")
}

func publishEvent(t *testing.T, taskID, event string) {
	t.Helper()
	panel := paho.NewClient(paho.NewClientOptions().AddBroker(testBrokerURL).SetClientID("test-panel"))
	if token := panel.Connect(); !token.WaitTimeout(5*time.Second) || token.Error() != nil {
		t.Fatalf("panel connect: %v", token.Error())
	}
	defer panel.Disconnect(250)
	topic := "home/task/" + taskID + "/" + event
	if token := panel.Publish(topic, 1, false, []byte{}); !token.WaitTimeout(5*time.Second) || token.Error() != nil {
		t.Fatalf("panel publish %s: %v", topic, token.Error())
	}
}

// retainedState subscribes like a panel that just connected and returns the
// retained state of the task, waiting up to 10 seconds for the backend to
// publish it.
func retainedState(t *testing.T, taskID string) string {
	t.Helper()
	var state string
	waitFor(t, "the retained state of "+taskID, func() bool {
		received := make(chan string, 1)
		panel := paho.NewClient(paho.NewClientOptions().AddBroker(testBrokerURL).SetClientID("test-panel-state"))
		if token := panel.Connect(); !token.WaitTimeout(5*time.Second) || token.Error() != nil {
			t.Fatalf("panel connect: %v", token.Error())
		}
		defer panel.Disconnect(250)
		panel.Subscribe("home/task/"+taskID+"/state", 1, func(_ paho.Client, m paho.Message) {
			if m.Retained() {
				received <- string(m.Payload())
			}
		}).WaitTimeout(5 * time.Second)
		select {
		case state = <-received:
			return true
		case <-time.After(500 * time.Millisecond):
			return false
		}
	})
	return state
}

// TestBackendStoresADonePressedOnThePanel runs the whole backend against
// real PostgreSQL and Mosquitto: a press published by the panel becomes one
// stored completion, and a second press right after it is a duplicate.
func TestBackendStoresADonePressedOnThePanel(t *testing.T) {
	logs := &logRecorder{}
	settings := config.Config{
		DatabaseURL: testDatabaseURL,
		MQTTBroker:  testBrokerURL,
		TasksFile: writeTasksFile(t, `
tasks:
  - id: fountain
    name: Refill the fountain
    schedule: interval
    interval: 72h
    yellow_threshold: 12h
  - id: collect-paper
    name: Put out the paper
    schedule: calendar
    yellow_threshold: 7h
`),
		CalendarFile: writeCalendarFile(t, time.Now().AddDate(0, 0, 10)),
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	stopped := make(chan error, 1)
	go func() {
		stopped <- run(ctx, slog.New(slog.NewJSONHandler(logs, nil)), settings, services{now: time.Now})
	}()

	waitFor(t, "backend_ready", func() bool { return slices.Contains(logs.events(t), "backend_ready") })
	// A panel that connects now gets the retained states published at start-up.
	if got := retainedState(t, "fountain"); got != "up_to_date" {
		t.Errorf("retained state of fountain = %q, want up_to_date", got)
	}
	if got := retainedState(t, "collect-paper"); got != "up_to_date" {
		t.Errorf("retained state of collect-paper = %q, want up_to_date", got)
	}
	pressedAfter := time.Now()
	publishDone(t, "fountain")

	db, err := store.Open(context.Background(), testDatabaseURL)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer db.Close()
	var latest *domain.Completion
	waitFor(t, "the stored completion", func() bool {
		latest, err = db.LatestCompletion(context.Background(), "fountain")
		return err == nil && latest != nil
	})
	if latest.Source != domain.SourcePanel || latest.CompletedAt.Before(pressedAfter.Add(-time.Second)) {
		t.Errorf("completion = %+v, want source panel and a receive time after %s", *latest, pressedAfter)
	}

	publishDone(t, "fountain")
	waitFor(t, "done_event_duplicate", func() bool { return slices.Contains(logs.events(t), "done_event_duplicate") })

	cancel()
	select {
	case err := <-stopped:
		if err != nil {
			t.Fatalf("run returned an error: %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("run did not stop within 10 s of the shutdown request")
	}
	events := logs.events(t)
	if !slices.Contains(events, "notifications_disabled") {
		t.Errorf("events = %v, want notifications_disabled without a sender", events)
	}
	if events[0] != "backend_started" || events[len(events)-1] != "backend_stopped" {
		t.Errorf("events = %v, want backend_started first and backend_stopped last", events)
	}
}

// TestRunFailsFastOnAnInvalidTasksFile checks that a broken task file stops
// the backend at start-up, before it touches the database or the broker.
func TestRunFailsFastOnAnInvalidTasksFile(t *testing.T) {
	settings := config.Config{
		DatabaseURL: "postgres://nobody@127.0.0.1:1/none",
		MQTTBroker:  "tcp://127.0.0.1:1",
		TasksFile:   writeTasksFile(t, "tasks: []\n"),
	}

	// The timeout only bounds a broken run; a correct one returns at once.
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	err := run(ctx, slog.New(slog.NewJSONHandler(&bytes.Buffer{}, nil)), settings, services{now: time.Now})
	if err == nil || !strings.Contains(err.Error(), "no tasks") {
		t.Errorf("run = %v, want an error about the task file", err)
	}
}

func TestAnUnknownArgumentPrintsTheUsage(t *testing.T) {
	for _, arguments := range [][]string{{"chek"}, {"check", "now"}, {"healthcheck", "now"}} {
		var stdout, stderr bytes.Buffer
		if code := execute(arguments, &stdout, &stderr); code != 2 || !strings.Contains(stderr.String(), "usage: kronos [check | healthcheck]") {
			t.Errorf("execute(%q) = %d with %q, want 2 and the usage", arguments, code, stderr.String())
		}
	}
}

// freeAddress returns a local address that nothing uses.
func freeAddress(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("find a free port: %v", err)
	}
	defer listener.Close()
	return listener.Addr().String()
}

// relay forwards TCP connections to a real service, until it is cut.
type relay struct {
	address, target string

	mu          sync.Mutex
	listener    net.Listener
	connections []net.Conn
}

// newRelay returns a relay to target, a host and port.
func newRelay(t *testing.T, target string) *relay {
	t.Helper()
	r := &relay{address: freeAddress(t), target: target}
	r.restore(t)
	t.Cleanup(r.cut)
	return r
}

func (r *relay) restore(t *testing.T) {
	t.Helper()
	listener, err := net.Listen("tcp", r.address)
	if err != nil {
		t.Fatalf("open the relay: %v", err)
	}
	r.mu.Lock()
	r.listener = listener
	r.mu.Unlock()
	go func() {
		for {
			from, err := listener.Accept()
			if err != nil {
				return // cut
			}
			to, err := net.Dial("tcp", r.target)
			if err != nil {
				from.Close()
				continue
			}
			r.mu.Lock()
			r.connections = append(r.connections, from, to)
			r.mu.Unlock()
			go func() { _, _ = io.Copy(to, from); to.Close() }()
			go func() { _, _ = io.Copy(from, to); from.Close() }()
		}
	}()
}

// cut closes every connection and refuses new ones, like a stopped service.
func (r *relay) cut() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.listener.Close()
	for _, connection := range r.connections {
		connection.Close()
	}
	r.connections = nil
}

// OD-030: the health check of a running backend fails while its database or
// its broker is gone, names it, and passes again when it is back.
func TestHealthcheckNamesALostDatabaseOrBroker(t *testing.T) {
	databaseURL, err := url.Parse(testDatabaseURL)
	if err != nil {
		t.Fatalf("database address: %v", err)
	}
	database := newRelay(t, databaseURL.Host)
	databaseURL.Host = database.address
	broker := newRelay(t, strings.TrimPrefix(testBrokerURL, "tcp://"))

	address := freeAddress(t)
	t.Setenv("KRONOS_HEALTH_ADDRESS", address)
	healthcheck := func() (int, string) {
		var stdout, stderr bytes.Buffer
		return execute([]string{"healthcheck"}, &stdout, &stderr), stderr.String()
	}
	healthy := func() bool { code, _ := healthcheck(); return code == 0 }

	settings := config.Config{
		DatabaseURL:   databaseURL.String(),
		MQTTBroker:    "tcp://" + broker.address,
		HealthAddress: address,
		TasksFile: writeTasksFile(t, `
tasks:
  - id: fountain
    name: Refill the fountain
    schedule: interval
    interval: 72h
    yellow_threshold: 12h
`),
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	stopped := make(chan error, 1)
	go func() {
		stopped <- run(ctx, slog.New(slog.NewJSONHandler(io.Discard, nil)), settings, services{now: time.Now})
	}()
	waitFor(t, "a healthy backend", healthy)

	for _, lost := range []struct {
		name  string
		relay *relay
	}{{"database", database}, {"broker", broker}} {
		lost.relay.cut()
		waitFor(t, "failed: "+lost.name, func() bool {
			code, message := healthcheck()
			return code == 1 && strings.HasSuffix(message, "failed: "+lost.name+"\n")
		})
		lost.relay.restore(t)
		waitFor(t, "a healthy backend after the "+lost.name+" came back", healthy)
	}

	cancel()
	if err := <-stopped; err != nil {
		t.Errorf("run = %v, want nil", err)
	}
}

// OD-030: `kronos healthcheck` succeeds only while the backend runs.
func TestHealthcheckFollowsTheRunningBackend(t *testing.T) {
	address := freeAddress(t)
	t.Setenv("KRONOS_HEALTH_ADDRESS", address)
	healthcheck := func() (int, string) {
		var stdout, stderr bytes.Buffer
		return execute([]string{"healthcheck"}, &stdout, &stderr), stderr.String()
	}
	if code, _ := healthcheck(); code != 1 {
		t.Errorf("healthcheck without a backend = %d, want 1", code)
	}

	logs := &logRecorder{}
	settings := config.Config{
		DatabaseURL:   testDatabaseURL,
		MQTTBroker:    testBrokerURL,
		HealthAddress: address,
		TasksFile: writeTasksFile(t, `
tasks:
  - id: fountain
    name: Refill the fountain
    schedule: interval
    interval: 72h
    yellow_threshold: 12h
`),
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	stopped := make(chan error, 1)
	go func() {
		stopped <- run(ctx, slog.New(slog.NewJSONHandler(logs, nil)), settings, services{now: time.Now})
	}()
	waitFor(t, "backend_ready", func() bool { return slices.Contains(logs.events(t), "backend_ready") })
	if code, message := healthcheck(); code != 0 {
		t.Errorf("healthcheck of a running backend = %d %q, want 0", code, message)
	}

	cancel()
	if err := <-stopped; err != nil {
		t.Errorf("run = %v, want nil", err)
	}
	if code, _ := healthcheck(); code != 1 {
		t.Errorf("healthcheck after the stop = %d, want 1", code)
	}
}

func TestHealthcheckNeedsTheAddress(t *testing.T) {
	t.Setenv("KRONOS_HEALTH_ADDRESS", "")
	var stdout, stderr bytes.Buffer
	if code := execute([]string{"healthcheck"}, &stdout, &stderr); code != 1 || !strings.Contains(stderr.String(), "KRONOS_HEALTH_ADDRESS") {
		t.Errorf("healthcheck = %d %q, want 1 and the name of the variable", code, stderr.String())
	}
}

// chat records the messages that would go to Telegram.
type chat struct {
	mu       sync.Mutex
	messages []string
	buttons  []notify.Button // of the latest message
	pressed  chan string     // data of the buttons pressed; nil if none ever is
	answers  chan string
	asked    chan string // commands written in the chat
	replies  chan notify.Message
}

func (c *chat) Send(_ context.Context, message notify.Message) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.messages = append(c.messages, message.Text)
	c.buttons = message.Buttons
	return nil
}

func (c *chat) Listen(ctx context.Context, press func(ctx context.Context, data string) string, commands notify.Commands, _ *slog.Logger) {
	for {
		select {
		case <-ctx.Done():
			return
		case data := <-c.pressed:
			c.answers <- press(ctx, data)
		case command := <-c.asked:
			if found, ok := commands.Find(command); ok {
				c.replies <- found.Answer(ctx)
			} else {
				c.replies <- notify.Message{Text: "unknown command"}
			}
		}
	}
}

func (c *chat) sent() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return slices.Clone(c.messages)
}

// TestBackendNotifiesOnceAcrossARestart runs the whole backend with a red
// task: one message when it is red, and after a restart the next evening only
// the reminder, because the notification log in PostgreSQL remembers the first
// message (J-007).
func TestBackendNotifiesOnceAcrossARestart(t *testing.T) {
	// Noon in Rome, outside the quiet hours whenever the test runs. The year
	// is past, so tasks that other tests create today are never red here.
	noon := time.Date(2020, time.January, 20, 11, 0, 0, 0, time.UTC)
	settings := config.Config{DatabaseURL: testDatabaseURL, MQTTBroker: testBrokerURL, TasksFile: writeTasksFile(t, `
tasks:
  - id: litter
    name: Clean the litter box
    schedule: interval
    interval: 24h
    yellow_threshold: 4h
`)}
	household := &chat{}
	runUntil := func(now time.Time, what string, condition func(events []string) bool) {
		t.Helper()
		logs := &logRecorder{}
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		stopped := make(chan error, 1)
		go func() {
			stopped <- run(ctx, slog.New(slog.NewJSONHandler(logs, nil)), settings,
				services{now: func() time.Time { return now }, sender: household})
		}()
		waitFor(t, what, func() bool { return condition(logs.events(t)) })
		cancel()
		select {
		case err := <-stopped:
			if err != nil {
				t.Fatalf("run: %v", err)
			}
		case <-time.After(10 * time.Second):
			t.Fatal("run did not stop within 10 s")
		}
	}
	ready := func(events []string) bool { return slices.Contains(events, "backend_ready") }

	runUntil(noon.Add(-48*time.Hour), "the first start, which creates the task", ready)
	if got := household.sent(); len(got) != 0 {
		t.Fatalf("messages about a new task = %q, want none", got)
	}
	runUntil(noon, "the message", func([]string) bool { return len(household.sent()) > 0 })
	runUntil(noon.Add(31*time.Hour), "the reminder", func([]string) bool { return len(household.sent()) > 1 })
	want := []string{"Da fare:\n- Clean the litter box", "Ancora da fare:\n- Clean the litter box"}
	if got := household.sent(); !slices.Equal(got, want) {
		t.Errorf("messages = %q, want %q", got, want)
	}
}

// Without a token the sender and the buttons are nil themselves, not a nil bot
// inside an interface, which run would take for a configured one.
func TestNewServicesHasNoBotWithoutTelegramSettings(t *testing.T) {
	if services, err := newServices(config.Config{}); err != nil || services.sender != nil || services.listener != nil {
		t.Errorf("newServices without settings = %+v, want no sender and no buttons", services)
	}
	want := telegram.NewBot("123456:test-token", "-1")
	got, _ := newServices(config.Config{TelegramToken: "123456:test-token", TelegramChatID: "-1"})
	if !reflect.DeepEqual(got.sender, want) || !reflect.DeepEqual(got.listener, want) {
		t.Error("newServices with settings does not use the bot with that token and chat")
	}
}

// slowSender is still busy for a moment after the shutdown starts.
type slowSender struct {
	started  chan struct{}
	finished atomic.Bool
}

func (s *slowSender) Send(ctx context.Context, _ notify.Message) error {
	close(s.started)
	<-ctx.Done()
	time.Sleep(300 * time.Millisecond)
	s.finished.Store(true)
	return ctx.Err()
}

// sharedCalendar records the events that would go to Google.
type sharedCalendar struct {
	mu     sync.Mutex
	titles []string
}

func (c *sharedCalendar) Names(context.Context) ([]string, error) { return nil, nil }

func (c *sharedCalendar) Put(_ context.Context, event agenda.Event) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.titles = append(c.titles, event.Title)
	return nil
}

func (c *sharedCalendar) Delete(context.Context, string) error { return nil }

func TestBackendWritesTheSharedCalendar(t *testing.T) {
	settings := config.Config{DatabaseURL: testDatabaseURL, MQTTBroker: testBrokerURL, TasksFile: writeTasksFile(t, `
tasks:
  - id: agenda-test
    name: Dust the shelves
    schedule: interval
    interval: 24h
    yellow_threshold: 1h
`)}
	calendar := &sharedCalendar{}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	stopped := make(chan error, 1)
	go func() {
		stopped <- run(ctx, slog.New(slog.NewJSONHandler(&logRecorder{}, nil)), settings, services{now: time.Now, shared: calendar})
	}()
	waitFor(t, "the event", func() bool {
		calendar.mu.Lock()
		defer calendar.mu.Unlock()
		return slices.Contains(calendar.titles, "Dust the shelves")
	})
	cancel()
	if err := <-stopped; err != nil {
		t.Errorf("run: %v", err)
	}
}

func TestNewServicesHasASharedCalendarOnlyWithItsSettings(t *testing.T) {
	if services, err := newServices(config.Config{}); services.shared != nil || err != nil {
		t.Errorf("without settings: %+v, %v", services, err)
	}
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	file, err := json.Marshal(map[string]string{"client_email": "a@example.com",
		"private_key": string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}))})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "google-calendar.key")
	settings := config.Config{GoogleCalendarID: "private-id", GoogleKeyFile: path}
	if _, err := newServices(settings); err == nil || !strings.Contains(err.Error(), "KRONOS_GOOGLE_KEY_FILE") {
		t.Errorf("without the file: %v, want an error that names the variable", err)
	}
	if err := os.WriteFile(path, file, 0o600); err != nil {
		t.Fatal(err)
	}
	if services, err := newServices(settings); err != nil || services.shared == nil || services.sender != nil {
		t.Errorf("services = %+v, %v, want only the shared calendar", services, err)
	}
}

// run must not close the database while a message is still being handled, or
// a message sent at that moment could not be marked delivered.
func TestRunWaitsForTheNotifierAtShutdown(t *testing.T) {
	// Later than the clock of the restart test, so its messages never
	// include this task.
	noon := time.Date(2021, time.January, 20, 11, 0, 0, 0, time.UTC)
	tasks := []domain.Task{{ID: "plants", Name: "Water the plants", Schedule: domain.ScheduleInterval, Interval: 24 * time.Hour, YellowThreshold: time.Hour}}
	if err := store.Migrate(context.Background(), testDatabaseURL); err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(context.Background(), testDatabaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.SyncTasks(context.Background(), tasks, noon.Add(-48*time.Hour)); err != nil {
		t.Fatal(err)
	}
	settings := config.Config{DatabaseURL: testDatabaseURL, MQTTBroker: testBrokerURL, TasksFile: writeTasksFile(t, `
tasks:
  - id: plants
    name: Water the plants
    schedule: interval
    interval: 24h
    yellow_threshold: 1h
`)}
	sender := &slowSender{started: make(chan struct{})}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	stopped := make(chan error, 1)
	go func() {
		stopped <- run(ctx, slog.New(slog.NewJSONHandler(&logRecorder{}, nil)), settings,
			services{now: func() time.Time { return noon }, sender: sender})
	}()
	select {
	case <-sender.started:
	case <-time.After(10 * time.Second):
		t.Fatal("no message within 10 s")
	}
	cancel()
	select {
	case err := <-stopped:
		if err != nil || !sender.finished.Load() {
			t.Errorf("run returned %v with the send finished = %v, want nil after it finished", err, sender.finished.Load())
		}
	case <-time.After(10 * time.Second):
		t.Fatal("run did not stop within 10 s")
	}
}

// J-010: a press by mistake turns an overdue task green, and the undo brings
// the red back at once, not at the next periodic refresh.
func TestBackendUndoesAMistakenPress(t *testing.T) {
	start := time.Date(2022, time.January, 20, 11, 0, 0, 0, time.UTC)
	var elapsed atomic.Int64
	now := func() time.Time { return start.Add(time.Duration(elapsed.Load())) }
	settings := config.Config{DatabaseURL: testDatabaseURL, MQTTBroker: testBrokerURL, TasksFile: writeTasksFile(t, `
tasks:
  - id: undo-test
    name: Water the garden
    schedule: interval
    interval: 24h
    yellow_threshold: 1h
`)}
	logs := &logRecorder{}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	stopped := make(chan error, 1)
	go func() { stopped <- run(ctx, slog.New(slog.NewJSONHandler(logs, nil)), settings, services{now: now}) }()
	logged := func(event string) func() bool {
		return func() bool { return slices.Contains(logs.events(t), event) }
	}
	waitFor(t, "backend_ready", logged("backend_ready"))
	elapsed.Store(int64(48 * time.Hour))
	publishEvent(t, "undo-test", "done")
	waitFor(t, "the stored completion", logged("done_event_received"))
	if got := retainedState(t, "undo-test"); got != "up_to_date" {
		t.Errorf("state after the press = %q, want up_to_date", got)
	}
	publishEvent(t, "undo-test", "undo")
	waitFor(t, "the undo", logged("undo_event_applied"))
	waitFor(t, "the red state", func() bool { return retainedState(t, "undo-test") == "overdue" })
	cancel()
	if err := <-stopped; err != nil {
		t.Errorf("run: %v", err)
	}
}

// FR-061: without a panel, the button under the message marks the task done.
func TestBackendStoresADonePressedInTheChat(t *testing.T) {
	start := time.Date(2023, time.January, 20, 11, 0, 0, 0, time.UTC)
	tasks := []domain.Task{{ID: "button-test", Name: "Water the roses", Schedule: domain.ScheduleInterval, Interval: 24 * time.Hour, YellowThreshold: time.Hour}}
	if err := store.Migrate(context.Background(), testDatabaseURL); err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(context.Background(), testDatabaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.SyncTasks(context.Background(), tasks, start.Add(-48*time.Hour)); err != nil {
		t.Fatal(err)
	}
	settings := config.Config{DatabaseURL: testDatabaseURL, MQTTBroker: testBrokerURL, TasksFile: writeTasksFile(t, `
tasks:
  - id: button-test
    name: Water the roses
    schedule: interval
    interval: 24h
    yellow_threshold: 1h
`)}
	household := &chat{pressed: make(chan string), answers: make(chan string, 1),
		asked: make(chan string), replies: make(chan notify.Message, 1)}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	stopped := make(chan error, 1)
	go func() {
		stopped <- run(ctx, slog.New(slog.NewJSONHandler(&logRecorder{}, nil)), settings,
			services{now: func() time.Time { return start }, sender: household, listener: household})
	}()
	waitFor(t, "the message", func() bool { return len(household.sent()) > 0 })
	household.mu.Lock()
	buttons := household.buttons
	household.mu.Unlock()
	// Other tests share the database, so the message can list their tasks too.
	index := slices.IndexFunc(buttons, func(b notify.Button) bool { return strings.Contains(b.Label, "Water the roses") })
	if index < 0 {
		t.Fatalf("buttons = %v, want one for the task", buttons)
	}

	select {
	case household.pressed <- buttons[index].Data:
	case <-time.After(10 * time.Second):
		t.Fatal("nobody listens for presses")
	}
	if answer := <-household.answers; answer != "Segnato come fatto: Water the roses" {
		t.Errorf("answer = %q", answer)
	}
	latest, err := db.LatestCompletion(context.Background(), "button-test")
	if err != nil || latest == nil || latest.Source != domain.SourceTelegram || !latest.CompletedAt.Equal(start) {
		t.Errorf("completion = %+v, %v, want one from telegram at %s", latest, err, start)
	}
	waitFor(t, "the green state", func() bool { return retainedState(t, "button-test") == "up_to_date" })

	// FR-062: the state of the tasks on request.
	select {
	case household.asked <- "/stato":
	case <-time.After(10 * time.Second):
		t.Fatal("nobody listens for the command")
	}
	const line = "- Water the roses: scadenza 21/01 alle 12:00, ultima volta 20/01 alle 12:00"
	if status := <-household.replies; !strings.Contains(status.Text, line) {
		t.Errorf("status = %q, want the line %q", status.Text, line)
	}
	// FR-063: the next collections. This backend has no calendar.
	household.asked <- "/raccolta"
	if collections := <-household.replies; collections.Text != "Nessun calendario della raccolta caricato." {
		t.Errorf("collections = %q", collections.Text)
	}
	// FR-064: the commands themselves.
	household.asked <- "/aiuto"
	if help := <-household.replies; !strings.Contains(help.Text, "/stato - ") || !strings.Contains(help.Text, "/raccolta - ") {
		t.Errorf("help = %q, want both commands", help.Text)
	}
	cancel()
	if err := <-stopped; err != nil {
		t.Errorf("run: %v", err)
	}
}
