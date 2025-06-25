package log

import (
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
	"os"
	"path/filepath"
	"testing"
)

func TestRotatingFileLogger(t *testing.T) {
	// Get absolute path to verify log file later
	absLogPath, err := filepath.Abs(logFilePath)
	assert.NoError(t, err, "Failed to get absolute path")

	// Create logger with small file size to trigger rotation
	config := LoggerConfig{
		EnableCloudLogging: false,
		LogMaxSizeMB:       1, // Small size to trigger rotation
		LogMaxBackups:      2,
		LogMaxAgeDays:      1,
	}

	// Initialize logger
	logger := NewLogger(config)
	assert.NotNil(t, logger)

	// Write enough logs to trigger rotation
	for i := 0; i < 10000; i++ {
		logger.Info("This is a test log message that should eventually fill the 1MB log file",
			zap.Int("iteration", i),
			zap.String("data", "some additional data to make the log entry larger"))
	}
	logger.Sync()

	// Verify log file was created using absolute path
	fileInfo, err := os.Stat(absLogPath)
	assert.NoError(t, err, "Log file should exist at %s", absLogPath)
	assert.NotZero(t, fileInfo.Size(), "Log file should not be empty")

	// Test GetLogger functionality
	retrievedLogger := GetLogger()
	assert.NotNil(t, retrievedLogger)
}

func TestLoggerInitialization(t *testing.T) {
	// Test default initialization
	logger := GetLogger()
	assert.NotNil(t, logger)

	// Test re-initialization doesn't panic
	logger = GetLogger()
	assert.NotNil(t, logger)
}
