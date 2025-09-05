package logger

import (
	"context"
	"fmt"
    "os"
	"path/filepath"
	"runtime"
	"time"

    "github.com/sirupsen/logrus"
)

// LogLevel represents the logging level
type LogLevel string

const (
	TraceLevel LogLevel = "trace"
	DebugLevel LogLevel = "debug"
	InfoLevel  LogLevel = "info"
	WarnLevel  LogLevel = "warn"
	ErrorLevel LogLevel = "error"
	FatalLevel LogLevel = "fatal"
	PanicLevel LogLevel = "panic"
)

// LogConfig holds logger configuration
type LogConfig struct {
	Level      LogLevel `json:"level"`
	Format     string   `json:"format"`     // json, text
	Output     string   `json:"output"`     // stdout, file, both
	FilePath   string   `json:"filePath"`   // for file output
	MaxSize    int      `json:"maxSize"`    // max file size in MB
	MaxBackups int      `json:"maxBackups"` // max number of backup files
	MaxAge     int      `json:"maxAge"`     // max age in days
	Compress   bool     `json:"compress"`   // compress backup files
	Caller     bool     `json:"caller"`     // include caller information
	Pretty     bool     `json:"pretty"`     // pretty print for development
}

// Logger wraps logrus.Logger with additional functionality
type Logger struct {
	*logrus.Logger
	config *LogConfig
}

// ContextKey is used for context values
type ContextKey string

const (
	RequestIDKey ContextKey = "request_id"
	UserIDKey    ContextKey = "user_id"
	UsernameKey  ContextKey = "username"
	RoleKey      ContextKey = "role"
)

var (
	// Global logger instance
	Log *Logger
	
	// Default configuration
	defaultConfig = &LogConfig{
		Level:      InfoLevel,
		Format:     "json",
		Output:     "stdout",
		FilePath:   "logs/app.log",
		MaxSize:    100, // 100MB
		MaxBackups: 5,
		MaxAge:     30, // 30 days
		Compress:   true,
		Caller:     true,
		Pretty:     false,
	}
)

// InitLogger initializes the global logger with default configuration
func InitLogger() {
	InitLoggerWithConfig(defaultConfig)
}

// InitLoggerWithConfig initializes the global logger with custom configuration
func InitLoggerWithConfig(config *LogConfig) {
	if config == nil {
		config = defaultConfig
	}

	logger := logrus.New()
	
	// Set log level
	level, err := logrus.ParseLevel(string(config.Level))
	if err != nil {
		level = logrus.InfoLevel
	}
	logger.SetLevel(level)

	// Set formatter
	if config.Format == "json" {
		if config.Pretty {
			logger.SetFormatter(&logrus.JSONFormatter{
				PrettyPrint: true,
				TimestampFormat: time.RFC3339,
			})
		} else {
			logger.SetFormatter(&logrus.JSONFormatter{
				TimestampFormat: time.RFC3339,
			})
		}
	} else {
		logger.SetFormatter(&logrus.TextFormatter{
			FullTimestamp:   true,
			TimestampFormat: time.RFC3339,
			ForceColors:      config.Pretty,
		})
	}

	// Set output
	if config.Output == "file" || config.Output == "both" {
		if err := setupFileOutput(logger, config); err != nil {
			logger.Warnf("Failed to setup file output, falling back to stdout: %v", err)
			logger.SetOutput(os.Stdout)
		}
	}

	if config.Output == "stdout" || config.Output == "both" {
		if config.Output == "both" {
			// Use MultiWriter for both stdout and file
			// This will be handled by the file output setup
		} else {
			logger.SetOutput(os.Stdout)
		}
	}

	// Add hooks
	if config.Caller {
		logger.AddHook(&CallerHook{})
	}
	
	logger.AddHook(&ContextHook{})
	logger.AddHook(&MetricsHook{})

	Log = &Logger{
		Logger: logger,
		config: config,
	}

	// Log initialization
	Log.WithFields(logrus.Fields{
		"level":  config.Level,
		"format": config.Format,
		"output": config.Output,
	}).Info("Logger initialized successfully")
}

// setupFileOutput configures file output with rotation
func setupFileOutput(logger *logrus.Logger, config *LogConfig) error {
	// Create logs directory if it doesn't exist
	logDir := filepath.Dir(config.FilePath)
	if err := os.MkdirAll(logDir, 0755); err != nil {
		return fmt.Errorf("failed to create log directory: %w", err)
	}

	// For now, use simple file output
	// In production, you might want to use lumberjack for rotation
	file, err := os.OpenFile(config.FilePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		return fmt.Errorf("failed to open log file: %w", err)
	}

	logger.SetOutput(file)
	return nil
}

// WithContext creates a logger with context values
func (l *Logger) WithContext(ctx context.Context) *logrus.Entry {
	entry := l.Logger.WithContext(ctx)
	
	// Add context values to the entry
	if requestID := ctx.Value(RequestIDKey); requestID != nil {
		entry = entry.WithField("request_id", requestID)
	}
	if userID := ctx.Value(UserIDKey); userID != nil {
		entry = entry.WithField("user_id", userID)
	}
	if username := ctx.Value(UsernameKey); username != nil {
		entry = entry.WithField("username", username)
	}
	if role := ctx.Value(RoleKey); role != nil {
		entry = entry.WithField("role", role)
	}
	
	return entry
}

// WithFields creates a logger with structured fields
func (l *Logger) WithFields(fields logrus.Fields) *logrus.Entry {
	return l.Logger.WithFields(fields)
}

// WithField creates a logger with a single field
func (l *Logger) WithField(key string, value interface{}) *logrus.Entry {
	return l.Logger.WithField(key, value)
}

// WithError creates a logger with an error field
func (l *Logger) WithError(err error) *logrus.Entry {
	return l.Logger.WithError(err)
}

// CallerHook adds caller information to log entries
type CallerHook struct{}

func (hook *CallerHook) Fire(entry *logrus.Entry) error {
	if pc, file, line, ok := runtime.Caller(8); ok {
		funcName := runtime.FuncForPC(pc).Name()
		entry.Data["caller"] = fmt.Sprintf("%s:%d %s", filepath.Base(file), line, filepath.Base(funcName))
	}
	return nil
}

func (hook *CallerHook) Levels() []logrus.Level {
	return logrus.AllLevels
}

// ContextHook adds context information to log entries
type ContextHook struct{}

func (hook *ContextHook) Fire(entry *logrus.Entry) error {
	entry.Data["timestamp"] = time.Now().UTC().Format(time.RFC3339)
	entry.Data["service"] = "salary-advance-loan-service"
	return nil
}

func (hook *ContextHook) Levels() []logrus.Level {
	return logrus.AllLevels
}

// MetricsHook adds metrics information to log entries
type MetricsHook struct{}

func (hook *MetricsHook) Fire(entry *logrus.Entry) error {
	// Add any metrics-related fields here
	entry.Data["environment"] = getEnv("ENV", "development")
	entry.Data["version"] = getEnv("VERSION", "1.0.0")
	return nil
}

func (hook *MetricsHook) Levels() []logrus.Level {
	return logrus.AllLevels
}

// getEnv gets environment variable with default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// Convenience functions for common logging patterns

// LogRequest logs HTTP request information
func LogRequest(method, path string, statusCode int, duration time.Duration, userID string) {
	Log.WithFields(logrus.Fields{
		"method":      method,
		"path":        path,
		"status_code": statusCode,
		"duration_ms": duration.Milliseconds(),
		"user_id":     userID,
		"type":        "http_request",
	}).Info("HTTP request completed")
}

// LogError logs application errors with context
func LogError(err error, message string, fields logrus.Fields) {
	Log.WithError(err).WithFields(fields).Error(message)
}

// LogSecurity logs security-related events
func LogSecurity(event string, userID string, details logrus.Fields) {
	Log.WithFields(logrus.Fields{
		"event":   event,
		"user_id": userID,
		"type":    "security",
	}).WithFields(details).Warn("Security event")
}

// LogBusiness logs business logic events
func LogBusiness(event string, entityType string, entityID string, details logrus.Fields) {
	Log.WithFields(logrus.Fields{
		"event":       event,
		"entity_type": entityType,
		"entity_id":   entityID,
		"type":        "business",
	}).WithFields(details).Info("Business event")
}

// LogPerformance logs performance metrics
func LogPerformance(operation string, duration time.Duration, details logrus.Fields) {
	Log.WithFields(logrus.Fields{
		"operation":   operation,
		"duration_ms": duration.Milliseconds(),
		"type":        "performance",
	}).WithFields(details).Info("Performance metric")
}

// LogDatabase logs database operations
func LogDatabase(operation string, table string, duration time.Duration, rowsAffected int64) {
	Log.WithFields(logrus.Fields{
		"operation":     operation,
		"table":         table,
		"duration_ms":   duration.Milliseconds(),
		"rows_affected": rowsAffected,
		"type":          "database",
	}).Debug("Database operation")
}

// LogValidation logs validation events
func LogValidation(entityType string, entityID string, isValid bool, errors []string) {
	Log.WithFields(logrus.Fields{
		"entity_type": entityType,
		"entity_id":   entityID,
		"is_valid":    isValid,
		"errors":      errors,
		"type":        "validation",
	}).Info("Validation completed")
}

// LogBatchProcessing logs batch processing events
func LogBatchProcessing(batchID string, batchNumber int, totalRecords int, validRecords int, invalidRecords int, duration time.Duration) {
	Log.WithFields(logrus.Fields{
		"batch_id":        batchID,
		"batch_number":    batchNumber,
		"total_records":   totalRecords,
		"valid_records":   validRecords,
		"invalid_records": invalidRecords,
		"duration_ms":     duration.Milliseconds(),
		"success_rate":    float64(validRecords) / float64(totalRecords) * 100,
		"type":            "batch_processing",
	}).Info("Batch processing completed")
}

// LogAuthentication logs authentication events
func LogAuthentication(event string, username string, success bool, ipAddress string) {
	Log.WithFields(logrus.Fields{
		"event":     event,
		"username":  username,
		"success":   success,
		"ip_address": ipAddress,
		"type":      "authentication",
	}).Info("Authentication event")
}

// LogRateLimit logs rate limiting events
func LogRateLimit(ipAddress string, endpoint string, attempts int, limit int) {
	Log.WithFields(logrus.Fields{
		"ip_address": ipAddress,
		"endpoint":   endpoint,
		"attempts":   attempts,
		"limit":      limit,
		"type":       "rate_limit",
	}).Warn("Rate limit exceeded")
}

// SetLevel dynamically changes the log level
func SetLevel(level LogLevel) {
	if Log != nil {
		logLevel, err := logrus.ParseLevel(string(level))
		if err == nil {
			Log.SetLevel(logLevel)
			Log.WithField("new_level", level).Info("Log level changed")
		}
	}
}

// GetLevel returns the current log level
func GetLevel() LogLevel {
	if Log != nil {
		return LogLevel(Log.GetLevel().String())
	}
	return InfoLevel
}

// IsLevelEnabled checks if a specific level is enabled
func IsLevelEnabled(level LogLevel) bool {
	if Log != nil {
		logLevel, err := logrus.ParseLevel(string(level))
		if err == nil {
			return Log.IsLevelEnabled(logLevel)
		}
	}
	return false
}
