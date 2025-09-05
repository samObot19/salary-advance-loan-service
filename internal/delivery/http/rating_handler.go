package http

import (
    "net/http"
    "github.com/gin-gonic/gin"
    "github.com/samObot19/salary-advance-loan-service/internal/usecase"
)

type RatingHandler struct {
    usecase *usecase.RatingUsecase
}

func NewRatingHandler(u *usecase.RatingUsecase) *RatingHandler {
    return &RatingHandler{usecase: u}
}

func (h *RatingHandler) RegisterRoutes(r *gin.RouterGroup) {
    r.GET("/ratings/:customerId", h.GetCustomerRating)
    r.GET("/ratings/:customerId/breakdown", h.GetCustomerRatingWithBreakdown)
}

func (h *RatingHandler) GetCustomerRating(c *gin.Context) {
    customerID := c.Param("customerId")
    // You may want to fetch initial balance from customer repo
    initialBalance := 1000.0 
    rating, err := h.usecase.GenerateAndSaveRating(c.Request.Context(), customerID, initialBalance)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, rating)
}

func (h *RatingHandler) GetCustomerRatingWithBreakdown(c *gin.Context) {
    customerID := c.Param("customerId")
    initialBalance := 1000.0 // This should be fetched from customer data
    
    breakdown, err := h.usecase.GenerateRatingBreakdown(c.Request.Context(), customerID, initialBalance)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, breakdown)
}