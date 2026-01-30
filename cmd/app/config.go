package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type config struct {
	Secret            string `json:"secret" yaml:"secret"`
	SessionCookieName string `json:"sessionCookieName" yaml:"sessionCookieName"`
	Difficulty        string `json:"difficulty" yaml:"difficulty"`
}

func loadConfig() (config, error) {
	configPath := os.Getenv("CONFIG_PATH")
	if configPath != "" {
		return loadConfigFromFile(configPath)
	}

	cfg := defaultConfig()
	if v := os.Getenv("APP_SECRET"); v != "" {
		cfg.Secret = v
	}
	if v := os.Getenv("APP_SESSION_COOKIE_NAME"); v != "" {
		cfg.SessionCookieName = v
	}
	if v := os.Getenv("APP_DIFFICULTY"); v != "" {
		cfg.Difficulty = v
	}

	return cfg, nil
}

func loadConfigFromFile(path string) (config, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return config{}, fmt.Errorf("read config: %w", err)
	}

	cfg := defaultConfig()
	if err := unmarshalConfig(content, path, &cfg); err != nil {
		return config{}, err
	}

	if cfg.Secret == "" {
		return config{}, fmt.Errorf("config: secret is required")
	}
	if cfg.SessionCookieName == "" {
		return config{}, fmt.Errorf("config: sessionCookieName is required")
	}
	if cfg.Difficulty == "" {
		return config{}, fmt.Errorf("config: difficulty is required")
	}

	return cfg, nil
}

func unmarshalConfig(content []byte, path string, cfg *config) error {
	if ext := filepath.Ext(path); ext == ".json" {
		if err := json.Unmarshal(content, cfg); err != nil {
			return fmt.Errorf("parse json config: %w", err)
		}
		return nil
	}
	if err := yaml.Unmarshal(content, cfg); err != nil {
		return fmt.Errorf("parse yaml config: %w", err)
	}
	return nil
}

func defaultConfig() config {
	return config{
		Secret:            "Super tajne hasło",
		SessionCookieName: "sid",
		Difficulty:        "1337",
	}
}
