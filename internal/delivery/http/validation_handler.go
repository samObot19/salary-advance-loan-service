package http

import (
    "net/http"
    "github.com/gin-gonic/gin"
    "github.com/samObot19/salary-advance-loan-service/internal/usecase"
    "github.com/samObot19/salary-advance-loan-service/internal/domain"
)

type ValidationHandler struct {
    usecase *usecase.CustomerUsecase
}

func NewValidationHandler(u *usecase.CustomerUsecase) *ValidationHandler {
    return &ValidationHandler{usecase: u}
}

func (h *ValidationHandler) RegisterRoutes(r *gin.RouterGroup) {
    v := r.Group("/validate")
    v.POST("/customer", h.ValidateCustomer)
}

func (h *ValidationHandler) ValidateCustomer(c *gin.Context) {
    var customer domain.Customer
    if err := c.ShouldBindJSON(&customer); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    result := h.usecase.ValidateCustomer(customer)
    c.JSON(http.StatusOK, result)
}
