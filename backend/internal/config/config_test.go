package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Knos01/kronos/backend/internal/domain"
)

// environment returns a getenv function over a fixed map, so the tests never
// depend on the variables of the machine that runs them.
func environment(values map[string]string) func(string) string {
	return func(name string) string { return values[name] }
}

func completeEnvironment() map[string]string {
	return map[string]string{
		"KRONOS_DATABASE_URL":   "postgres://kronos:secret@localhost:5432/kronos",
		"KRONOS_MQTT_BROKER":    "tcp://localhost:1883",
		"KRONOS_MQTT_USERNAME":  "backend",
		"KRONOS_MQTT_PASSWORD":  "secret",
		"KRONOS_TASKS_FILE":     "/etc/kronos/tasks.yaml",
		"KRONOS_CALENDAR_FILE":  "/etc/kronos/calendar.yaml",
		"KRONOS_HEALTH_ADDRESS": "127.0.0.1:8081",
	}
}

func TestFromEnvReadsEverySetting(t *testing.T) {
	got, err := FromEnv(environment(completeEnvironment()))
	if err != nil {
		t.Fatalf("FromEnv: %v", err)
	}
	want := Config{
		DatabaseURL:   "postgres://kronos:secret@localhost:5432/kronos",
		MQTTBroker:    "tcp://localhost:1883",
		MQTTUsername:  "backend",
		MQTTPassword:  "secret",
		TasksFile:     "/etc/kronos/tasks.yaml",
		CalendarFile:  "/etc/kronos/calendar.yaml",
		HealthAddress: "127.0.0.1:8081",
	}
	if got != want {
		t.Errorf("FromEnv = %+v, want %+v", got, want)
	}
}

func TestFromEnvAllowsABrokerWithoutLogin(t *testing.T) {
	values := completeEnvironment()
	delete(values, "KRONOS_MQTT_USERNAME")
	delete(values, "KRONOS_MQTT_PASSWORD")

	if _, err := FromEnv(environment(values)); err != nil {
		t.Errorf("FromEnv without broker login: %v, want no error", err)
	}
}

func TestFromEnvTreatsTheCalendarFileAsOptional(t *testing.T) {
	values := completeEnvironment()
	delete(values, "KRONOS_CALENDAR_FILE")

	if got, err := FromEnv(environment(values)); err != nil || got.CalendarFile != "" {
		t.Errorf("FromEnv without a calendar file = %+v, %v; want no file and no error", got, err)
	}
}

func TestFromEnvNamesEveryMissingVariable(t *testing.T) {
	_, err := FromEnv(environment(map[string]string{"KRONOS_MQTT_BROKER": "tcp://localhost:1883"}))
	if err == nil {
		t.Fatal("FromEnv with missing variables succeeded, want an error")
	}
	for _, name := range []string{"KRONOS_DATABASE_URL", "KRONOS_TASKS_FILE"} {
		if !strings.Contains(err.Error(), name) {
			t.Errorf("error %q does not name %s", err, name)
		}
	}
}

// TestFromEnvKeepsSecretsOutOfErrors matters because start-up errors are logged.
func TestFromEnvKeepsSecretsOutOfErrors(t *testing.T) {
	values := completeEnvironment()
	delete(values, "KRONOS_TASKS_FILE")

	_, err := FromEnv(environment(values))
	if err == nil || strings.Contains(err.Error(), "secret") {
		t.Errorf("error = %v, want an error that does not contain the secrets", err)
	}
}

// writeFile writes a task or calendar file into a temporary folder.
func writeFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadTasksReadsIntervalAndCalendarTasks(t *testing.T) {
	path := writeFile(t, `
tasks:
  - id: fountain
    name: Refill the fountain
    schedule: interval
    interval: 72h
    yellow_threshold: 4h
  - id: collect-paper
    name: Put out the paper
    schedule: calendar
    yellow_threshold: 7h
`)

	got, err := LoadTasks(path)
	if err != nil {
		t.Fatalf("LoadTasks: %v", err)
	}
	want := []domain.Task{
		{ID: "fountain", Name: "Refill the fountain", Schedule: domain.ScheduleInterval, Interval: 72 * time.Hour, YellowThreshold: 4 * time.Hour},
		{ID: "collect-paper", Name: "Put out the paper", Schedule: domain.ScheduleCalendar, YellowThreshold: 7 * time.Hour},
	}
	if len(got) != len(want) {
		t.Fatalf("LoadTasks = %+v, want %+v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("task %d = %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestLoadTasksRejectsInvalidFiles(t *testing.T) {
	const valid = "    name: Refill the fountain\n    schedule: interval\n    interval: 72h\n    yellow_threshold: 4h\n"
	tests := []struct {
		name    string
		content string
		wantErr string
	}{
		{"no tasks", "tasks: []\n", "no tasks"},
		{"an invalid task ID", "tasks:\n  - id: Fountain\n" + valid, `"Fountain"`},
		{"a duplicate task ID", "tasks:\n  - id: fountain\n" + valid + "  - id: fountain\n" + valid, "duplicate"},
		{"a missing name", "tasks:\n  - id: fountain\n    schedule: interval\n    interval: 72h\n    yellow_threshold: 4h\n", "name"},
		{"an unknown schedule", "tasks:\n  - id: fountain\n    name: Refill\n    schedule: weekly\n    yellow_threshold: 4h\n", "schedule"},
		{"an interval task without interval", "tasks:\n  - id: fountain\n    name: Refill\n    schedule: interval\n    yellow_threshold: 4h\n", "interval"},
		{"a calendar task with an interval", "tasks:\n  - id: collect-paper\n    name: Paper\n    schedule: calendar\n    interval: 72h\n    yellow_threshold: 4h\n", "interval"},
		{"a missing yellow threshold", "tasks:\n  - id: fountain\n    name: Refill\n    schedule: interval\n    interval: 72h\n", "yellow_threshold"},
		{"a duration that is not one", "tasks:\n  - id: fountain\n    name: Refill\n    schedule: interval\n    interval: three days\n    yellow_threshold: 4h\n", "interval"},
		{"an unknown field", "tasks:\n  - id: fountain\n    colour: red\n" + valid, "colour"},
		{"an empty file", "", "is empty"},
		{"a blank name", "tasks:\n  - id: fountain\n    name: ' '\n    schedule: interval\n    interval: 72h\n    yellow_threshold: 4h\n", "name"},
		{"a second YAML document", "tasks:\n  - id: fountain\n" + valid + "---\ntasks: []\n", "one YAML document"},
		{"a threshold as long as the interval", "tasks:\n  - id: fountain\n    name: Refill\n    schedule: interval\n    interval: 4h\n    yellow_threshold: 4h\n", "shorter than the interval"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := writeFile(t, tt.content)
			_, err := LoadTasks(path)
			if err == nil {
				t.Fatalf("LoadTasks succeeded, want an error mentioning %q", tt.wantErr)
			}
			// The temporary path holds the test name, so it is removed before
			// the check: the message itself must name the problem.
			if message := strings.ReplaceAll(err.Error(), path, "<file>"); !strings.Contains(message, tt.wantErr) {
				t.Errorf("error = %q, want it to mention %q", err, tt.wantErr)
			}
		})
	}
}

func TestLoadTasksReportsAMissingFile(t *testing.T) {
	_, err := LoadTasks(filepath.Join(t.TempDir(), "absent.yaml"))
	if err == nil {
		t.Error("LoadTasks of a missing file succeeded, want an error")
	}
}

// TestTheExampleTasksFileLoads keeps the committed example valid.
func TestTheExampleTasksFileLoads(t *testing.T) {
	if _, err := LoadTasks(filepath.Join("..", "..", "config", "tasks.example.yaml")); err != nil {
		t.Errorf("LoadTasks of the example: %v", err)
	}
}

func TestLoadTasksReportsEveryMistakeAtOnce(t *testing.T) {
	_, err := LoadTasks(writeFile(t, `
tasks:
  - id: Fountain
    name: ""
    schedule: interval
    interval: 3 days
    yellow_threshold: soon
  - id: litter
    name: Clean the litter box
    schedule: weekly
    yellow_threshold: 1h
  - id: litter
    name: Clean the litter box again
    schedule: interval
    interval: 24h
    yellow_threshold: 1h
`))
	if err == nil {
		t.Fatal("LoadTasks succeeded, want an error")
	}
	for _, want := range []string{`id "Fountain"`, "name is missing", "interval: ", "yellow_threshold: ", `schedule "weekly"`, `duplicate task ID "litter"`} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error does not mention %q:\n%v", want, err)
		}
	}
}

func TestLoadTasksNamesTasksWithoutAnID(t *testing.T) {
	path := writeFile(t, "tasks:\n  - schedule: weekly\n    yellow_threshold: 1h\n  - name: Litter\n    schedule: interval\n    interval: 24h\n    yellow_threshold: 1h\n")
	_, err := LoadTasks(path)
	if err == nil {
		t.Fatal("LoadTasks succeeded, want an error")
	}
	want := `task 1: id "" must use only a-z, 0-9 and -
task 1: (no id): name is missing
task 1: (no id): schedule "weekly" must be interval or calendar
task 2: id "" must use only a-z, 0-9 and -`
	if got := strings.ReplaceAll(err.Error(), "task file "+path+", ", ""); got != want {
		t.Errorf("error:\n%s\nwant:\n%s", got, want)
	}
}

func TestFromEnvReadsTheTelegramSettings(t *testing.T) {
	values := completeEnvironment()
	values["KRONOS_TELEGRAM_TOKEN"] = "123456:secret"
	values["KRONOS_TELEGRAM_CHAT_ID"] = "-1000000000001"
	got, err := FromEnv(environment(values))
	if err != nil || got.TelegramToken != "123456:secret" || got.TelegramChatID != "-1000000000001" {
		t.Errorf("Telegram settings = %q, %q, %v", got.TelegramToken, got.TelegramChatID, err)
	}
}

func TestFromEnvReadsTheICloudSettings(t *testing.T) {
	icloud := map[string]string{"KRONOS_ICLOUD_USERNAME": "me", "KRONOS_ICLOUD_PASSWORD": "secret", "KRONOS_ICLOUD_CALENDAR": "Casa"}
	values := completeEnvironment()
	for name, value := range icloud {
		values[name] = value
	}
	got, err := FromEnv(environment(values))
	if err != nil || got.ICloudUsername != "me" || got.ICloudPassword != "secret" || got.ICloudCalendar != "Casa" {
		t.Errorf("iCloud settings = %q, %q, %q, %v", got.ICloudUsername, got.ICloudPassword, got.ICloudCalendar, err)
	}
	for missing := range icloud {
		values := completeEnvironment()
		for name, value := range icloud {
			if name != missing {
				values[name] = value
			}
		}
		if _, err := FromEnv(environment(values)); err == nil || !strings.Contains(err.Error(), missing) || strings.Contains(err.Error(), "secret") {
			t.Errorf("without %s: error = %v, want one naming it and no value", missing, err)
		}
	}
}

// Half a configuration is a mistake: without this check the household would
// silently get no notifications.
func TestFromEnvRejectsHalfATelegramConfiguration(t *testing.T) {
	for set, missing := range map[string]string{
		"KRONOS_TELEGRAM_TOKEN":   "KRONOS_TELEGRAM_CHAT_ID",
		"KRONOS_TELEGRAM_CHAT_ID": "KRONOS_TELEGRAM_TOKEN",
	} {
		values := completeEnvironment()
		values[set] = "secret"
		_, err := FromEnv(environment(values))
		if err == nil || !strings.Contains(err.Error(), missing) || strings.Contains(err.Error(), "secret") {
			t.Errorf("with only %s: error = %v, want one naming %s and no value", set, err, missing)
		}
	}
}
