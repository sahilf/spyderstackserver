package log

import (
	"errors"
	"fmt"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
	"os"
	"path/filepath"
)

var logger = zap.NewNop()

var (
	Warnf  = logger.Sugar().Warnf
	Infof  = logger.Sugar().Infof
	Debugf = logger.Sugar().Debugf
	Errorf = logger.Sugar().Errorf
)

// LoggerConfig represents the configuration for the logger
type LoggerConfig struct {
	EnableCloudLogging bool   // Whether cloud logging is enabled
	CloudEndpoint      string // Cloud logging endpoint
	AuthToken          string // Authentication token for the cloud logger
	Level              string
	Compress           bool
	LogMaxSizeMB       int // Maximum size of the log file in MB before rotation
	LogMaxBackups      int // Maximum number of old log files to keep
	LogMaxAgeDays      int // Maximum number of days to retain old log files
}

const logFilePath = ".logs/app.log"

var defaultConfig = LoggerConfig{
	EnableCloudLogging: false,
	LogMaxSizeMB:       100,
	LogMaxBackups:      3,
	LogMaxAgeDays:      2,
}

// newRotatingFileLogger creates a new Zap logger with log rotation
func newRotatingFileLogger(logFilePath string, maxSizeMB, maxBackups, maxAgeDays int, compress bool, level zapcore.Level) (*zap.Logger, error) {
	// Ensure directory exists
	dir := filepath.Dir(logFilePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create log directory: %w", err)
	}

	rotationLogger := &lumberjack.Logger{
		Filename:   logFilePath, // File path for the log file
		MaxSize:    maxSizeMB,   // Maximum size in MB before rotation
		MaxBackups: maxBackups,  // Maximum number of old files to retain
		MaxAge:     maxAgeDays,  // Maximum age in days before deleting old files
		Compress:   compress,    // Compress old log files
	}

	writeSyncer := zapcore.AddSync(rotationLogger)
	zap.NewProductionEncoderConfig()
	encoder := zapcore.NewJSONEncoder(zapcore.EncoderConfig{
		TimeKey:        "time",
		LevelKey:       "level",
		NameKey:        "logger",
		CallerKey:      "caller",
		MessageKey:     "msg",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    zapcore.LowercaseLevelEncoder,
		EncodeTime:     zapcore.ISO8601TimeEncoder,
		EncodeDuration: zapcore.SecondsDurationEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
	})
	core := zapcore.NewCore(encoder, writeSyncer, level)

	return zap.New(core, zap.AddCaller()), nil
}

// newCloudLogger creates a new cloud-based Zap logger
func newCloudLogger(config LoggerConfig) (*zap.Logger, error) {
	if config.CloudEndpoint == "" || config.AuthToken == "" {
		return nil, errors.New("CloudEndpoint or AuthToken not provided for cloud logging")
	}

	//TODO: Configure cloud logging
	cloudSyncer := zapcore.AddSync(nil) // Replace with actual cloud logging writer
	encoder := zapcore.NewJSONEncoder(zap.NewProductionEncoderConfig())
	core := zapcore.NewCore(encoder, cloudSyncer, zapcore.InfoLevel)

	return zap.New(core, zap.AddCaller()), nil
}

// NewLogger reconfigures the logger based on the provided configuration
func NewLogger(config LoggerConfig) *zap.Logger {
	var logr *zap.Logger
	var err error

	// Determine log level
	level := zapcore.InfoLevel
	if err := level.Set(config.Level); err != nil {
		// Default to info level if invalid level provided
		level = zapcore.InfoLevel
	}

	if config.EnableCloudLogging {
		logr, err = newCloudLogger(config)
		if err != nil {
			panic(err)
		}
	} else {
		logr, err = newRotatingFileLogger(logFilePath, config.LogMaxSizeMB, config.LogMaxBackups, config.LogMaxAgeDays, config.Compress, level)
	}
	if err != nil {
		panic(err)
	}
	*logger = *logr

	// Reinitialize the logging functions
	Warnf = logr.Sugar().Warnf
	Infof = logr.Sugar().Infof
	Debugf = logr.Sugar().Debugf
	Errorf = logr.Sugar().Errorf

	return logger
}

func GetLogger() *zap.Logger {
	if logger == zap.NewNop() {
		_ = NewLogger(defaultConfig)
	}
	return logger
}
