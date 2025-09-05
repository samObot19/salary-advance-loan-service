# Logging Implementation

This document describes the comprehensive logging implementation for the Salary Advance Loan Service.

## Overview

The logging system is built on top of [Logrus](https://github.com/sirupsen/logrus) and provides:

- **Structured Logging**: JSON and text formats
- **Multiple Output Destinations**: stdout, file, or both
- **Log Rotation**: Configurable file size and retention
- **Context-Aware Logging**: Request IDs, user information, and more
- **Performance Metrics**: Built-in performance and timing logging
- **Security Logging**: Authentication and security event tracking
- **Business Logic Logging**: Domain-specific event logging

## Configuration

### Basic Configuration

```go
import "github.com/samObot19/salary-advance-loan-service/internal/infrastructure/logger"

// Initialize with default configuration
logger.InitLogger()

// Initialize with custom configuration
logger.InitLoggerWithConfig(&logger.LogConfig{
    Level:      logger.InfoLevel,
    Format:     "json",
    Output:     "stdout",
    FilePath:   "logs/app.log",
    MaxSize:    100, // MB
    MaxBackups: 5,
    MaxAge:     30, // days
    Compress:   true,
    Caller:     true,
    Pretty:     false,
})
```

### Configuration Options

| Option | Type | Description | Default |
|--------|------|-------------|---------|
| `Level` | LogLevel | Log level (trace, debug, info, warn, error, fatal, panic) | info |
| `Format` | string | Output format (json, text) | json |
| `Output` | string | Output destination (stdout, file, both) | stdout |
| `FilePath` | string | Log file path | logs/app.log |
| `MaxSize` | int | Maximum file size in MB | 100 |
| `MaxBackups` | int | Maximum number of backup files | 5 |
| `MaxAge` | int | Maximum age in days | 30 |
| `Compress` | bool | Compress backup files | true |
| `Caller` | bool | Include caller information | true |
| `Pretty` | bool | Pretty print (for development) | false |

## Usage Patterns

### Basic Logging

```go
// Simple logging
logger.Log.Info("Application started")
logger.Log.Error("Something went wrong")
logger.Log.Debug("Debug information")

// With fields
logger.Log.WithFields(logger.Log.Fields{
    "user_id": "12345",
    "action":  "create_customer",
}).Info("Customer created")
```

### Context-Aware Logging

```go
// Add context to requests
ctx := context.WithValue(context.Background(), logger.RequestIDKey, "req-123")
ctx = context.WithValue(ctx, logger.UserIDKey, "user-456")
ctx = context.WithValue(ctx, logger.UsernameKey, "admin")

// Use context in logging
logger.Log.WithContext(ctx).Info("Processing request")
```

### Convenience Functions

The logger provides specialized functions for common logging patterns:

#### HTTP Request Logging
```go
logger.LogRequest("POST", "/api/customers", 201, time.Millisecond*200, "user-123")
```

#### Error Logging
```go
logger.LogError(err, "Database connection failed", logger.Log.Fields{
    "database": "postgres",
    "host":     "localhost:5432",
})
```

#### Security Logging
```go
logger.LogSecurity("failed_login", "user-123", logger.Log.Fields{
    "ip_address": "192.168.1.100",
    "attempts":   5,
})
```

#### Business Logic Logging
```go
logger.LogBusiness("customer_created", "customer", "cust-789", logger.Log.Fields{
    "account_number": "1234567890123",
    "balance":        1000.50,
})
```

#### Performance Logging
```go
logger.LogPerformance("database_query", time.Millisecond*50, logger.Log.Fields{
    "table":        "customers",
    "rows_returned": 25,
})
```

#### Database Logging
```go
logger.LogDatabase("SELECT", "customers", time.Millisecond*30, 25)
```

#### Validation Logging
```go
logger.LogValidation("customer", "cust-123", true, []string{})
```

#### Batch Processing Logging
```go
logger.LogBatchProcessing("batch-456", 1, 100, 95, 5, time.Second*2)
```

#### Authentication Logging
```go
logger.LogAuthentication("login", "admin", true, "192.168.1.100")
```

#### Rate Limiting Logging
```go
logger.LogRateLimit("192.168.1.100", "/login", 6, 5)
```

## Log Levels

The logger supports all standard log levels:

- **Trace**: Very detailed information
- **Debug**: Detailed information for debugging
- **Info**: General information
- **Warn**: Warning messages
- **Error**: Error messages
- **Fatal**: Fatal errors (exits application)
- **Panic**: Panic errors (exits application)

### Dynamic Level Changes

```go
// Change log level at runtime
logger.SetLevel(logger.DebugLevel)

// Check if level is enabled
if logger.IsLevelEnabled(logger.DebugLevel) {
    logger.Log.Debug("Debug level is enabled")
}

// Get current level
currentLevel := logger.GetLevel()
```

## Output Formats

### JSON Format (Production)
```json
{
  "level": "info",
  "msg": "Customer created successfully",
  "timestamp": "2024-01-15T10:30:00Z",
  "service": "salary-advance-loan-service",
  "environment": "production",
  "version": "1.0.0",
  "caller": "customer_handler.go:45 createCustomer",
  "user_id": "12345",
  "action": "create_customer",
  "component": "customer_handler",
  "duration": 150
}
```

### Text Format (Development)
```
2024-01-15T10:30:00Z INFO Customer created successfully caller=customer_handler.go:45 createCustomer user_id=12345 action=create_customer component=customer_handler duration=150
```

## File Rotation

The logger supports automatic log file rotation:

- **MaxSize**: Maximum file size before rotation (default: 100MB)
- **MaxBackups**: Maximum number of backup files to keep (default: 5)
- **MaxAge**: Maximum age of backup files in days (default: 30)
- **Compress**: Compress backup files (default: true)

## Middleware Integration

The logger includes middleware for automatic request logging:

```go
// Add to router
r.Use(middleware.RequestLoggingMiddleware())
r.Use(middleware.ContextLoggingMiddleware())
r.Use(middleware.ErrorLoggingMiddleware())
```

This automatically logs:
- HTTP requests with timing
- Request IDs for tracing
- User context information
- Panic recovery

## Environment-Specific Configuration

### Development
```go
logger.InitLoggerWithConfig(&logger.LogConfig{
    Level:      logger.DebugLevel,
    Format:     "text",
    Output:     "stdout",
    Pretty:     true,
    Caller:     true,
})
```

### Staging
```go
logger.InitLoggerWithConfig(&logger.LogConfig{
    Level:      logger.InfoLevel,
    Format:     "json",
    Output:     "both",
    FilePath:   "logs/staging.log",
    MaxSize:    200,
    MaxBackups: 10,
})
```

### Production
```go
logger.InitLoggerWithConfig(&logger.LogConfig{
    Level:      logger.WarnLevel,
    Format:     "json",
    Output:     "file",
    FilePath:   "/var/log/salary-advance/app.log",
    MaxSize:    500,
    MaxBackups: 10,
    MaxAge:     90,
    Compress:   true,
})
```

## Best Practices

### 1. Use Structured Logging
```go
// Good
logger.Log.WithFields(logger.Log.Fields{
    "user_id": userID,
    "action":  "create_customer",
    "duration": duration,
}).Info("Customer created successfully")

// Avoid
logger.Log.Info("Customer created successfully")
```

### 2. Include Context
```go
// Good
logger.Log.WithContext(ctx).WithFields(logger.Log.Fields{
    "customer_id": customerID,
}).Info("Processing customer")

// Avoid
logger.Log.Info("Processing customer")
```

### 3. Use Appropriate Levels
```go
// Good
logger.Log.Debug("Database query executed") // Debug info
logger.Log.Info("Customer created")          // Normal operation
logger.Log.Warn("Rate limit exceeded")      // Warning
logger.Log.Error("Database connection failed") // Error

// Avoid
logger.Log.Info("Database query executed") // Too verbose for info
logger.Log.Error("Customer created")        // Not an error
```

### 4. Log Security Events
```go
// Always log authentication events
logger.LogAuthentication("login", username, success, ipAddress)
logger.LogSecurity("failed_login", userID, details)
logger.LogRateLimit(ipAddress, endpoint, attempts, limit)
```

### 5. Performance Monitoring
```go
// Log performance metrics
start := time.Now()
// ... do work ...
duration := time.Since(start)
logger.LogPerformance("operation_name", duration, details)
```

## Monitoring and Alerting

The structured JSON logs can be easily integrated with log aggregation systems:

- **ELK Stack**: Elasticsearch, Logstash, Kibana
- **Fluentd**: Log collection and processing
- **Prometheus**: Metrics collection
- **Grafana**: Visualization and alerting

### Example Queries

```json
// Find all failed logins
{
  "query": {
    "bool": {
      "must": [
        {"term": {"type": "authentication"}},
        {"term": {"success": false}}
      ]
    }
  }
}

// Find slow requests
{
  "query": {
    "bool": {
      "must": [
        {"term": {"type": "http_request"}},
        {"range": {"duration_ms": {"gte": 1000}}}
      ]
    }
  }
}
```

## Troubleshooting

### Common Issues

1. **Logs not appearing**: Check log level configuration
2. **File permissions**: Ensure write permissions for log directory
3. **Disk space**: Monitor log file sizes and rotation
4. **Performance**: Use appropriate log levels in production

### Debug Mode

Enable debug logging for troubleshooting:

```go
logger.SetLevel(logger.DebugLevel)
```

This will show detailed information about:
- Database queries
- HTTP requests
- Business logic flow
- Performance metrics
