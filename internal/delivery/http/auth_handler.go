package http

import (
    "net/http"
    "github.com/gin-gonic/gin"
    "github.com/sirupsen/logrus"
    "github.com/samObot19/salary-advance-loan-service/internal/usecase"
    "github.com/samObot19/salary-advance-loan-service/internal/delivery/middleware"
    "github.com/samObot19/salary-advance-loan-service/internal/infrastructure/logger"
)

type AuthHandler struct {
    usecase *usecase.AuthUsecase
}

func NewAuthHandler(authUsecase *usecase.AuthUsecase) *AuthHandler {
    return &AuthHandler{usecase: authUsecase}
}

func (h *AuthHandler) RegisterRoutes(r *gin.Engine) {
    r.POST("/signup", h.SignUp)
    // Apply rate limiting only to login route
    r.POST("/login", middleware.RateLimitLogin(), h.Login)
}

func (h *AuthHandler) SignUp(c *gin.Context) {
    var req struct {
        Username string `json:"username"`
        Password string `json:"password"`
        Role     string `json:"role"`
    }
    if err := c.ShouldBindJSON(&req); err != nil {
        logger.LogError(err, "Failed to bind signup request", logrus.Fields{
            "component": "auth_handler",
            "action":    "signup",
            "ip":        c.ClientIP(),
        })
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    
    err := h.usecase.SignUp(c.Request.Context(), req.Username, req.Password, req.Role)
    if err != nil {
        logger.LogError(err, "Signup failed", logrus.Fields{
            "component": "auth_handler",
            "action":    "signup",
            "username":  req.Username,
            "role":      req.Role,
            "ip":        c.ClientIP(),
        })
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    
    logger.LogAuthentication("signup", req.Username, true, c.ClientIP())
    c.JSON(http.StatusCreated, gin.H{"message": "User created"})
}

func (h *AuthHandler) Login(c *gin.Context) {
    var req struct {
        Username string `json:"username"`
        Password string `json:"password"`
    }
    if err := c.ShouldBindJSON(&req); err != nil {
        logger.LogError(err, "Failed to bind login request", logrus.Fields{
            "component": "auth_handler",
            "action":    "login",
            "ip":        c.ClientIP(),
        })
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    
    token, err := h.usecase.Login(c.Request.Context(), req.Username, req.Password)
    if err != nil {
        logger.LogAuthentication("login", req.Username, false, c.ClientIP())
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
        return
    }
    
    logger.LogAuthentication("login", req.Username, true, c.ClientIP())
    c.JSON(http.StatusOK, gin.H{"token": token})
}
