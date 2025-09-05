package middleware

import (
    "github.com/gin-gonic/gin"
    "github.com/samObot19/salary-advance-loan-service/internal/infrastructure/security"
)

// AuthzMiddleware checks for JWT and required roles
func AuthzMiddleware(roles ...string) gin.HandlerFunc {
    return security.JWTAuthMiddleware(roles...)
}
