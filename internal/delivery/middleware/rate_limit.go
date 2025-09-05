package middleware

import (
    "net/http"
    "github.com/gin-gonic/gin"
    "github.com/samObot19/salary-advance-loan-service/internal/infrastructure/limiter"
    "time"
)

var loginLimiter = limiter.NewLimiter(5, time.Minute)

func RateLimitLogin() gin.HandlerFunc {
    return func(c *gin.Context) {
        ip := c.ClientIP()
        if !loginLimiter.Allow(ip) {
            c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"error": "Too many login attempts. Please try again later."})
            return
        }
        c.Next()
    }
}
