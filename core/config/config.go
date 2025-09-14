// Placeholder: Configuration parsing and hot-reload
// Copyright 2025 Alex1997377. All rights reserved.
// Use of this source code is governed by the Apache 2.0
// license that can be found in the LICENSE file.

package config

import (
	"context"
	"fmt"
	"os"

	"github.com/fsnotify/fsnotify"
	"github.com/spf13/viper"
)

// TODO: High: Реализовать UnmarshalYAML с валидацией (LogDirs, RetentionMs). Изучить server/config.go (NATS).
// TODO: Med: Добавить hot-reload через fsnotify. Изучить server/config.go (метод Reload).
// TODO: Low: Поддержка K8s CRD через controller-runtime.

type Config struct {
	LogDirs        []string `yaml:"log_dirs"`
	BrokerID       int      `yaml:"broker_id"`
	Replication    int      `yaml:"replication_factor"`
	RetentionMs    int64    `yaml:"retention_ms"`
	QuotaWindowSec int      `yaml:"quota_window_sec"`
	GRPCPort       int      `yaml:"grpc_port"`
	RemoteEnabled  bool     `yaml:"remote_storage_enabled"`
}

func (c *Config) UnmarshalYAML(unmarshal func(interface{}) error) error {
	type rawConfig Config
	raw := &rawConfig{}
	if err := unmarshal(raw); err != nil {
		return err
	}
	if len(raw.LogDirs) == 0 {
		return fmt.Errorf("log_dirs cannot be empty")
	}
	if raw.RetentionMs <= 0 {
		return fmt.Errorf("retention_ms must be positive")
	}
	if raw.GRPCPort <= 0 {
		return fmt.Errorf("grpc_port must be positive")
	}
	*c = Config(*raw)
	return nil
}

func LoadConfig(path string) (*Config, error) {
	viper.SetConfigFile(path)
	if err := viper.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("failed to read config: %w", err)
	}
	cfg := &Config{}
	if err := viper.Unmarshal(cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}
	return cfg, nil
}

func WatchConfig(ctx context.Context, onChange func(*Config)) error {
	viper.WatchConfig()
	viper.OnConfigChange(func(e fsnotify.Event) {
		cfg, err := LoadConfig(e.Name)
		if err != nil {
			return
		}
		onChange(cfg)
	})
	return nil
}

func (c *Config) LoadFromEnv() {
	if podName := os.Getenv("K8S_POD_NAME"); podName != "" {
		c.BrokerID = hashPodName(podName) // Пример хэширования для BrokerID
	}
}

func hashPodName(name string) int {
	// Простое хэширование для примера
	hash := 0
	for _, c := range name {
		hash += int(c)
	}
	return hash % 1000
}