package middleware

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"github.com/samObot19/salary-advance-loan-service/internal/infrastructure/logger"
)

// RequestLoggingMiddleware logs HTTP requests with detailed information
func RequestLoggingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		
		// Generate request ID
		requestID := uuid.New().String()
		c.Header("X-Request-ID", requestID)
		
		// Add request ID to context
		ctx := context.WithValue(c.Request.Context(), logger.RequestIDKey, requestID)
		c.Request = c.Request.WithContext(ctx)
		
		// Process request
		c.Next()
		
		// Calculate duration
		duration := time.Since(start)
		
		// Get user information from context if available
		userID := ""
		username := ""
		if user, exists := c.Get("user_id"); exists {
			userID = user.(string)
		}
		if user, exists := c.Get("username"); exists {
			username = user.(string)
		}
		
		// Log request
		logger.LogRequest(
			c.Request.Method,
			c.Request.URL.Path,
			c.Writer.Status(),
			duration,
			userID,
		)
		
		// Log additional details for errors
		if c.Writer.Status() >= 400 {
			logger.LogError(
				nil,
				"HTTP request failed",
				logrus.Fields{
					"request_id": requestID,
					"method":     c.Request.Method,
					"path":       c.Request.URL.Path,
					"status":     c.Writer.Status(),
					"duration":   duration,
					"user_id":    userID,
					"username":   username,
					"ip":         c.ClientIP(),
					"user_agent": c.Request.UserAgent(),
				},
			)
		}
	}
}

// ContextLoggingMiddleware adds logging context to requests
func ContextLoggingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Add request context to logger
		ctx := c.Request.Context()
		
		// Add user information if available
		if userID, exists := c.Get("user_id"); exists {
			ctx = context.WithValue(ctx, logger.UserIDKey, userID)
		}
		if username, exists := c.Get("username"); exists {
			ctx = context.WithValue(ctx, logger.UsernameKey, username)
		}
		if role, exists := c.Get("role"); exists {
			ctx = context.WithValue(ctx, logger.RoleKey, role)
		}
		
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}

// ErrorLoggingMiddleware logs panics and errors
func ErrorLoggingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				// Log panic
				logger.LogError(
					nil,
					"Panic recovered",
					logrus.Fields{
						"error":      err,
						"method":     c.Request.Method,
						"path":       c.Request.URL.Path,
						"ip":         c.ClientIP(),
						"user_agent": c.Request.UserAgent(),
					},
				)
				
				// Return 500 error
				c.JSON(500, gin.H{
					"error": "Internal server error",
				})
				c.Abort()
			}
		}()
		
		c.Next()
	}
}
