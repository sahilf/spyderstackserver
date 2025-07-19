package config

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"time"
)

const EnvConfigPath = "CONFIG_PATH"

// Config represents the structure of the configuration file

type MongoDBCollection struct {
	Name    string        `json:"name"`
	Timeout time.Duration `json:"timeout"`
}

type JWTTokens struct {
	Secret string        `json:"secret"`
	Expiry time.Duration `json:"expiry"`
}

type Config struct {
	RedisService struct {
		Host     string `json:"host"`
		Port     int    `json:"port"`
		Password string `json:"password"`
	} `json:"redisService"`
	JWTService struct {
		Tokens map[string]JWTTokens `json:"tokens"`
	} `json:"jwtService"`
	GoogleService struct {
		ClientID     string `json:"clientID"`
		ClientSecret string `json:"clientSecret"`
		RedirectURL  string `json:"redirectURL"`
	} `json:"googleService"`
	MongoDBService struct {
		Host        string                       `json:"host"`
		Database    string                       `json:"database"`
		Password    string                       `json:"password"`
		Username    string                       `json:"userName"`
		Collections map[string]MongoDBCollection `json:"collections"`
	} `json:"mongoDBService"`
	LogService struct {
		Level              string `json:"level"`
		MaxSizeMB          int    `json:"maxSizeMB"`
		MaxBackups         int    `json:"maxBackups"`
		MaxAgeDays         int    `json:"maxAgeDays"`
		Compress           bool   `json:"compress"`
		EnableCloudLogging bool   `json:"enableCloudLogging"`
		CloudEndpoint      string `json:"cloudEndpoint"`
		AuthToken          string `json:"authToken"`
	} `json:"logService"`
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
