package config

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"
)

const EnvConfigPath = "CONFIG_PATH"

// Config represents the structure of the configuration file

type Config struct {
}

// Internal global variable to store the configuration (unexported)
var (
	cfg        *Config
	configLock sync.Mutex
)

// LoadConfig initializes the global config on the first call and returns a copy of the config on subsequent calls.
func LoadConfig() (*Config, error) {
	configLock.Lock()
	defer configLock.Unlock()

	// Test: Check if the global config is already initialized
	if cfg != nil {
		// Create a dup of the global configuration
		dup := *cfg
		return &dup, nil
	}

	// Set: Initialize the global configuration
	filePath := os.Getenv(EnvConfigPath)
	if filePath == "" {
		return nil, fmt.Errorf("CONFIG_PATH environment variable is not set")
	}

	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	expandedData := os.ExpandEnv(string(data))

	var newConfig Config
	if err := json.Unmarshal([]byte(expandedData), &newConfig); err != nil {
		return nil, fmt.Errorf("error unmarshaling config: %w", err)
	}

	// Set the global configuration
	cfg = &newConfig

	// Return a dup of the global configuration
	dup := *cfg
	return &dup, nil
}
