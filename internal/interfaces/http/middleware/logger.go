package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/rizkyalamsyah_dev/library-golang/pkg/logger"
	"github.com/sirupsen/logrus"
)

const RequestIDKey = "request_id"

// Logger middleware for structured logging with logrus
func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Generate request ID
		requestID := uuid.New().String()
		c.Set(RequestIDKey, requestID)

		// Start timer
		start := time.Now()
		path := c.Request.URL.Path
		raw := c.Request.URL.RawQuery

		// Process request
		c.Next()

		// Calculate latency
		latency := time.Since(start)
		clientIP := c.ClientIP()
		method := c.Request.Method
		statusCode := c.Writer.Status()
		
		if raw != "" {
			path = path + "?" + raw
		}

		// Get user info from context if available
		userID, exists := c.Get(UserIDKey)
		userEmail, _ := c.Get(UserEmailKey)

		// Build log fields
		fields := logrus.Fields{
			"request_id": requestID,
			"client_ip":  clientIP,
			"method":     method,
			"path":       path,
			"status":     statusCode,
			"latency":    latency.String(),
			"latency_ms": latency.Milliseconds(),
		}

		// Add user info if authenticated
		if exists {
			fields["user_id"] = userID
			if userEmail != nil {
				fields["user_email"] = userEmail
			}
		}

		// Log based on status code
		entry := logger.GetLogger().WithFields(fields)

		msg := "HTTP Request"
		switch {
		case statusCode >= 500:
			entry.Error(msg)
		case statusCode >= 400:
			entry.Warn(msg)
		case statusCode >= 300:
			entry.Info(msg)
		default:
			entry.Info(msg)
		}
	}
}

// GetRequestID retrieves request ID from Gin context
func GetRequestID(c *gin.Context) string {
	requestID, exists := c.Get(RequestIDKey)
	if !exists {
		return ""
	}

	if id, ok := requestID.(string); ok {
		return id
	}

	return ""
}
