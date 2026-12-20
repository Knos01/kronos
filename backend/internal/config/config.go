// Package config reads the backend's settings: runtime settings and secrets
// from environment variables, and the task list from a YAML file whose path
// is one of those variables (AD-017).
package config

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/Knos01/kronos/backend/internal/domain"
	"go.yaml.in/yaml/v3"
)

// Config holds the backend's runtime settings.
type Config struct {
	DatabaseURL  string // KRONOS_DATABASE_URL, required; holds the database password
	MQTTBroker   string // KRONOS_MQTT_BROKER, required, for example tcp://localhost:1883
	MQTTUsername string // KRONOS_MQTT_USERNAME, optional
	MQTTPassword string // KRONOS_MQTT_PASSWORD, optional, secret
	TasksFile    string // KRONOS_TASKS_FILE, required
	CalendarFile string // RED stub
}

// FromEnv reads the settings with getenv, normally os.Getenv. It reports
// every missing required variable at once. Errors name variables, never
// values, because they are logged.
func FromEnv(getenv func(string) string) (Config, error) {
	config := Config{
		DatabaseURL:  getenv("KRONOS_DATABASE_URL"),
		MQTTBroker:   getenv("KRONOS_MQTT_BROKER"),
		MQTTUsername: getenv("KRONOS_MQTT_USERNAME"),
		MQTTPassword: getenv("KRONOS_MQTT_PASSWORD"),
		TasksFile:    getenv("KRONOS_TASKS_FILE"),
	}
	required := []struct{ name, value string }{
		{"KRONOS_DATABASE_URL", config.DatabaseURL},
		{"KRONOS_MQTT_BROKER", config.MQTTBroker},
		{"KRONOS_TASKS_FILE", config.TasksFile},
	}
	var missing []string
	for _, variable := range required {
		if variable.value == "" {
			missing = append(missing, variable.name)
		}
	}
	if len(missing) > 0 {
		return Config{}, fmt.Errorf("missing environment variables: %s", strings.Join(missing, ", "))
	}
	return config, nil
}

// tasksFile is the YAML layout of the task file; see config/tasks.example.yaml.
type tasksFile struct {
	Tasks []taskEntry `yaml:"tasks"`
}

type taskEntry struct {
	ID              string `yaml:"id"`
	Name            string `yaml:"name"`
	Schedule        string `yaml:"schedule"`
	Interval        string `yaml:"interval"`
	YellowThreshold string `yaml:"yellow_threshold"`
}

// LoadTasks reads and checks the task file. Any mistake stops the backend
// at start-up, with the task and field named in the error.
func LoadTasks(path string) ([]domain.Task, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read task file: %w", err)
	}
	if len(bytes.TrimSpace(content)) == 0 {
		return nil, fmt.Errorf("task file %s is empty", path)
	}
	decoder := yaml.NewDecoder(bytes.NewReader(content))
	decoder.KnownFields(true) // a misspelt field is an error, not ignored
	var file tasksFile
	if err := decoder.Decode(&file); err != nil {
		return nil, fmt.Errorf("parse task file %s: %w", path, err)
	}
	// A second document after "---" would otherwise be ignored silently.
	var extra yaml.Node
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("task file %s must hold one YAML document", path)
	}
	if len(file.Tasks) == 0 {
		return nil, fmt.Errorf("task file %s has no tasks", path)
	}

	tasks := make([]domain.Task, 0, len(file.Tasks))
	seen := make(map[string]bool)
	for i, entry := range file.Tasks {
		task, err := entry.toTask()
		if err != nil {
			return nil, fmt.Errorf("task file %s, task %d: %w", path, i+1, err)
		}
		if seen[task.ID] {
			return nil, fmt.Errorf("task file %s: duplicate task ID %q", path, task.ID)
		}
		seen[task.ID] = true
		tasks = append(tasks, task)
	}
	return tasks, nil
}

// toTask checks one entry and converts it.
func (e taskEntry) toTask() (domain.Task, error) {
	if !domain.ValidTaskID(e.ID) {
		return domain.Task{}, fmt.Errorf("id %q must use only a-z, 0-9 and -", e.ID)
	}
	task := domain.Task{ID: e.ID, Name: strings.TrimSpace(e.Name), Schedule: domain.Schedule(e.Schedule)}
	if task.Name == "" {
		return domain.Task{}, fmt.Errorf("%s: name is missing", e.ID)
	}

	switch task.Schedule {
	case domain.ScheduleInterval:
		interval, err := positiveDuration(e.Interval)
		if err != nil {
			return domain.Task{}, fmt.Errorf("%s: interval: %w", e.ID, err)
		}
		task.Interval = interval
	case domain.ScheduleCalendar:
		if e.Interval != "" {
			return domain.Task{}, fmt.Errorf("%s: a calendar task has no interval", e.ID)
		}
	default:
		return domain.Task{}, fmt.Errorf("%s: schedule %q must be interval or calendar", e.ID, e.Schedule)
	}

	threshold, err := positiveDuration(e.YellowThreshold)
	if err != nil {
		return domain.Task{}, fmt.Errorf("%s: yellow_threshold: %w", e.ID, err)
	}
	task.YellowThreshold = threshold
	// Otherwise the task would turn yellow as soon as it is done.
	if task.Schedule == domain.ScheduleInterval && threshold >= task.Interval {
		return domain.Task{}, fmt.Errorf("%s: yellow_threshold %s must be shorter than the interval %s", e.ID, e.YellowThreshold, e.Interval)
	}
	return task, nil
}

// positiveDuration parses a Go duration such as 72h and requires it to be
// longer than zero and a whole number of seconds, which is what the database
// stores.
func positiveDuration(value string) (time.Duration, error) {
	if value == "" {
		return 0, errors.New("missing")
	}
	duration, err := time.ParseDuration(value)
	if err != nil {
		return 0, fmt.Errorf("%q is not a duration such as 72h", value)
	}
	if duration <= 0 || duration%time.Second != 0 {
		return 0, fmt.Errorf("%q must be a positive whole number of seconds", value)
	}
	return duration, nil
}
