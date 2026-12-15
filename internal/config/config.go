package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// Config holds all GeekTalk application settings.
type Config struct {
	DataDir   string   `json:"data_dir"`
	Port      int      `json:"port"`
	Bootstrap []string `json:"bootstrap"`
	LogLevel  string   `json:"log_level"`
}

// Default returns the default application configuration.
func Default() Config {
	home, err := os.UserHomeDir()
	if err != nil {
		home = "."
	}

	return Config{
		DataDir:   filepath.Join(home, ".geektalk"),
		Port:      4001,
		Bootstrap: []string{},
		LogLevel:  "info",
	}
}

// Load reads configuration from a JSON file.
// If the file does not exist, it returns the default configuration.
func Load(path string) (Config, error) {
	cfg := Default()

	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return cfg, nil
	}
	if err != nil {
		return Config{}, fmt.Errorf("reading config file %q: %w", path, err)
	}

	if err := json.Unmarshal(data, &cfg); err != nil {
		return Config{}, fmt.Errorf("parsing config file %q: %w", path, err)
	}

	return cfg, nil
}
