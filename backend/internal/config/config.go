package config

import "github.com/Knos01/kronos/backend/internal/domain"

// RED stub.

type Config struct {
	DatabaseURL, MQTTBroker, MQTTUsername, MQTTPassword, TasksFile string
}

func FromEnv(getenv func(string) string) (Config, error) { return Config{}, nil }

func LoadTasks(path string) ([]domain.Task, error) { return nil, nil }
