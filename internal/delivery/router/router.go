package router

import (
    "github.com/gin-gonic/gin"
    "github.com/samObot19/salary-advance-loan-service/internal/delivery/http"
    "github.com/samObot19/salary-advance-loan-service/internal/delivery/middleware"
)

// SetupRouter initializes Gin router and registers all routes and middleware
func SetupRouter(
    customerHandler *http.CustomerHandler,
    transactionHandler *http.TransactionHandler,
    ratingHandler *http.RatingHandler,
    authHandler *http.AuthHandler,
    validationHandler *http.ValidationHandler,
    batchHandler *http.BatchHandler,
) *gin.Engine {
    r := gin.Default()

    // Add logging middleware
    r.Use(middleware.RequestLoggingMiddleware())
    r.Use(middleware.ContextLoggingMiddleware())
    r.Use(middleware.ErrorLoggingMiddleware())

    // Public routes (no authentication required)
    authHandler.RegisterRoutes(r)

    // Protected routes - require authentication
    api := r.Group("/api")
    api.Use(middleware.AuthzMiddleware("admin", "uploader", "user"))

    // Admin-only routes
    admin := api.Group("/admin")
    admin.Use(middleware.AuthzMiddleware("admin"))
    batchHandler.RegisterRoutes(admin)

    // Uploader and Admin routes
    uploader := api.Group("/uploader")
    uploader.Use(middleware.AuthzMiddleware("uploader", "admin"))
    customerHandler.RegisterRoutes(uploader)
    transactionHandler.RegisterRoutes(uploader)
    ratingHandler.RegisterRoutes(uploader)
    validationHandler.RegisterRoutes(uploader)

    return r
}
