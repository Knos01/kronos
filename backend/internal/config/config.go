// Package config reads the backend's settings: runtime settings and secrets
// from environment variables, and the task list and collection calendar from
// YAML files whose paths are among those variables (AD-017).
package config

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Knos01/kronos/backend/internal/domain"
)

// Config holds the backend's runtime settings.
type Config struct {
	DatabaseURL  string // KRONOS_DATABASE_URL, required; holds the database password
	MQTTBroker   string // KRONOS_MQTT_BROKER, required, for example tcp://localhost:1883
	MQTTUsername string // KRONOS_MQTT_USERNAME, optional
	MQTTPassword string // KRONOS_MQTT_PASSWORD, optional, secret
	TasksFile    string // KRONOS_TASKS_FILE, required
	CalendarFile string // KRONOS_CALENDAR_FILE, required only for calendar tasks
	// The Telegram bot and the household's chat: both, or neither for a
	// backend without notifications, such as one on a development machine.
	TelegramToken  string // KRONOS_TELEGRAM_TOKEN, optional, secret
	TelegramChatID string // KRONOS_TELEGRAM_CHAT_ID, optional, private
	// The shared iCloud calendar: all three, or none for a backend without it.
	ICloudUsername string // KRONOS_ICLOUD_USERNAME, optional, private
	ICloudPassword string // KRONOS_ICLOUD_PASSWORD, optional, secret, app-specific
	ICloudCalendar string // KRONOS_ICLOUD_CALENDAR, optional, the calendar's name
	// HealthAddress is where GET /healthz answers; nowhere when empty.
	HealthAddress string // KRONOS_HEALTH_ADDRESS, optional, for example 127.0.0.1:8081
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
		CalendarFile: getenv("KRONOS_CALENDAR_FILE"),

		TelegramToken:  getenv("KRONOS_TELEGRAM_TOKEN"),
		TelegramChatID: getenv("KRONOS_TELEGRAM_CHAT_ID"),

		ICloudUsername: getenv("KRONOS_ICLOUD_USERNAME"),
		ICloudPassword: getenv("KRONOS_ICLOUD_PASSWORD"),
		ICloudCalendar: getenv("KRONOS_ICLOUD_CALENDAR"),

		HealthAddress: getenv("KRONOS_HEALTH_ADDRESS"),
	}
	required := []struct{ name, value string }{
		{"KRONOS_DATABASE_URL", config.DatabaseURL},
		{"KRONOS_MQTT_BROKER", config.MQTTBroker},
		{"KRONOS_TASKS_FILE", config.TasksFile},
	}
	// Half a Telegram configuration is a mistake, not a choice.
	if config.TelegramToken != "" || config.TelegramChatID != "" {
		required = append(required,
			struct{ name, value string }{"KRONOS_TELEGRAM_TOKEN", config.TelegramToken},
			struct{ name, value string }{"KRONOS_TELEGRAM_CHAT_ID", config.TelegramChatID})
	}
	if config.ICloudUsername != "" || config.ICloudPassword != "" || config.ICloudCalendar != "" {
		required = append(required,
			struct{ name, value string }{"KRONOS_ICLOUD_USERNAME", config.ICloudUsername},
			struct{ name, value string }{"KRONOS_ICLOUD_PASSWORD", config.ICloudPassword},
			struct{ name, value string }{"KRONOS_ICLOUD_CALENDAR", config.ICloudCalendar})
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
// at start-up. The error lists every mistake, with its task and field.
func LoadTasks(path string) ([]domain.Task, error) {
	var file tasksFile
	if err := decodeStrictYAML(path, "task file", &file); err != nil {
		return nil, err
	}
	if len(file.Tasks) == 0 {
		return nil, fmt.Errorf("task file %s has no tasks", path)
	}

	tasks := make([]domain.Task, 0, len(file.Tasks))
	seen := make(map[string]bool)
	var problems []error
	for i, entry := range file.Tasks {
		task, err := entry.toTask()
		if err != nil {
			problems = append(problems, prefixEach(fmt.Sprintf("task file %s, task %d", path, i+1), err))
		}
		if entry.ID != "" && seen[entry.ID] {
			problems = append(problems, fmt.Errorf("task file %s: duplicate task ID %q", path, entry.ID))
		}
		seen[entry.ID] = true
		tasks = append(tasks, task)
	}
	if len(problems) > 0 {
		return nil, errors.Join(problems...)
	}
	return tasks, nil
}

// prefixEach puts prefix before err or, when err joins several errors,
// before each of them, so every line of the message says where it belongs.
func prefixEach(prefix string, err error) error {
	joined, ok := err.(interface{ Unwrap() []error })
	if !ok {
		return fmt.Errorf("%s: %w", prefix, err)
	}
	var prefixed []error
	for _, one := range joined.Unwrap() {
		prefixed = append(prefixed, prefixEach(prefix, one))
	}
	return errors.Join(prefixed...)
}

// toTask checks one entry and converts it. The error joins every mistake.
func (e taskEntry) toTask() (domain.Task, error) {
	var problems []error
	name := e.ID // names the task in the messages
	if name == "" {
		name = "(no id)"
	}
	if !domain.ValidTaskID(e.ID) {
		problems = append(problems, fmt.Errorf("id %q must use only a-z, 0-9 and -", e.ID))
	}
	task := domain.Task{ID: e.ID, Name: strings.TrimSpace(e.Name), Schedule: domain.Schedule(e.Schedule)}
	if task.Name == "" {
		problems = append(problems, fmt.Errorf("%s: name is missing", name))
	}

	switch task.Schedule {
	case domain.ScheduleInterval:
		interval, err := positiveDuration(e.Interval)
		if err != nil {
			problems = append(problems, fmt.Errorf("%s: interval: %w", name, err))
		}
		task.Interval = interval
	case domain.ScheduleCalendar:
		if e.Interval != "" {
			problems = append(problems, fmt.Errorf("%s: a calendar task has no interval", name))
		}
	default:
		problems = append(problems, fmt.Errorf("%s: schedule %q must be interval or calendar", name, e.Schedule))
	}

	threshold, err := positiveDuration(e.YellowThreshold)
	if err != nil {
		problems = append(problems, fmt.Errorf("%s: yellow_threshold: %w", name, err))
	}
	task.YellowThreshold = threshold
	// Otherwise the task would turn yellow as soon as it is done. An interval
	// of zero was already reported above.
	if task.Interval > 0 && threshold >= task.Interval {
		problems = append(problems, fmt.Errorf("%s: yellow_threshold %s must be shorter than the interval %s", name, e.YellowThreshold, e.Interval))
	}
	return task, errors.Join(problems...)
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
