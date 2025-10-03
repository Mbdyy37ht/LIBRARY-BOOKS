# Logging System Documentation

## Overview
Aplikasi ini menggunakan **Logrus** sebagai structured logging library dengan JSON format untuk production-ready logging.

## Features
✅ Structured logging (JSON format)
✅ Log levels (Debug, Info, Warn, Error, Fatal)
✅ Request ID tracking
✅ HTTP request/response logging
✅ Business logic logging
✅ Configurable via environment variables

## Configuration

### Environment Variables (.env)
```env
# Logger Configuration
LOG_LEVEL=info              # debug, info, warn, error, fatal
LOG_FORMAT=json             # json or text
LOG_OUTPUT=stdout           # stdout or file
LOG_FILE_PATH=logs/app.log  # if output is file
LOG_REPORT_CALLER=false     # include caller info
```

## Log Levels

| Level | Description | When to Use |
|-------|-------------|-------------|
| **Debug** | Detailed information | Development, debugging |
| **Info** | General information | Normal operations |
| **Warn** | Warning messages | Recoverable issues |
| **Error** | Error messages | Errors that need attention |
| **Fatal** | Fatal errors | Application crashes |

## Usage Examples

### 1. Basic Logging
```go
import "github.com/rizkyalamsyah_dev/library-golang/pkg/logger"

// Simple messages
logger.Info("Server started")
logger.Infof("Server running on port %s", port)

// Error logging
logger.Error("Failed to connect")
logger.Errorf("Connection failed: %v", err)
```

### 2. Structured Logging with Fields
```go
import (
    "github.com/rizkyalamsyah_dev/library-golang/pkg/logger"
    "github.com/sirupsen/logrus"
)

// Single field
logger.WithField("user_id", 123).Info("User logged in")

// Multiple fields
logger.WithFields(logrus.Fields{
    "user_id": 123,
    "email": "user@example.com",
    "role": "admin",
}).Info("User created")

// With error
logger.WithError(err).Error("Failed to create user")
```

### 3. HTTP Request Logging
HTTP requests are automatically logged by the Logger middleware with:
- Request ID (UUID)
- Client IP
- HTTP Method
- Path
- Status Code
- Latency
- User ID (if authenticated)

Example output:
```json
{
  "level": "info",
  "msg": "HTTP Request",
  "time": "2024-10-03 09:58:45",
  "request_id": "abc-123-def-456",
  "client_ip": "127.0.0.1",
  "method": "POST",
  "path": "/api/categories",
  "status": 201,
  "latency": "15ms",
  "latency_ms": 15,
  "user_id": 1,
  "user_email": "admin@library.com"
}
```

## Best Practices

### ✅ DO
- Use appropriate log levels
- Include relevant context (user_id, request_id, etc.)
- Log important business events
- Log errors with error context
- Use structured fields instead of string concatenation

### ❌ DON'T
- Don't log sensitive information (passwords, tokens)
- Don't log too much in production (use debug level wisely)
- Don't use fmt.Printf() or log.Println() directly
- Don't log request/response bodies containing sensitive data

## Summary

The logging system provides:
- 📊 **Structured JSON logs** for easy parsing
- 🔍 **Request tracking** with unique IDs
- 📝 **Business event logging** across all layers
- ⚙️ **Configurable** via environment variables
- 🚀 **Production-ready** with proper log levels
