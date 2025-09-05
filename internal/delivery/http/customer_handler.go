package http

import (
    "net/http"
    "github.com/gin-gonic/gin"
    "github.com/samObot19/salary-advance-loan-service/internal/usecase"
    "github.com/samObot19/salary-advance-loan-service/internal/domain"
    "github.com/samObot19/salary-advance-loan-service/internal/infrastructure/logger"
)

type CustomerHandler struct {
    usecase *usecase.CustomerUsecase
}

func NewCustomerHandler(u *usecase.CustomerUsecase) *CustomerHandler {
    return &CustomerHandler{usecase: u}
}

func (h *CustomerHandler) RegisterRoutes(r *gin.RouterGroup) {
    cu := r.Group("/customers")
    cu.POST("/", h.CreateCustomer)
    cu.GET("/:id", h.GetCustomerByID)
    cu.GET("/", h.GetAllCustomers)
    cu.PUT("/:id", h.UpdateCustomer)
    cu.DELETE("/:id", h.DeleteCustomer)
}

func (h *CustomerHandler) CreateCustomer(c *gin.Context) {
    var customer domain.Customer
    logger.Log.Info("CreateCustomer endpoint called")
    if err := c.ShouldBindJSON(&customer); err != nil {
        logger.Log.Error("Failed to bind JSON: ", err)
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    if err := h.usecase.CreateCustomer(c.Request.Context(), &customer); err != nil {
        logger.Log.Error("Failed to create customer: ", err)
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    logger.Log.Info("Customer created: ", customer.ID)
    c.JSON(http.StatusCreated, customer)
}

func (h *CustomerHandler) GetCustomerByID(c *gin.Context) {
    id := c.Param("id")
    logger.Log.Infof("GetCustomerByID endpoint called for id: %s", id)
    customer, err := h.usecase.GetCustomerByID(c.Request.Context(), id)
    if err != nil {
        logger.Log.Error("Customer not found: ", err)
        c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
        return
    }
    logger.Log.Info("Customer retrieved: ", customer.ID)
    c.JSON(http.StatusOK, customer)
}

func (h *CustomerHandler) GetAllCustomers(c *gin.Context) {
    logger.Log.Info("GetAllCustomers endpoint called")
    customers, err := h.usecase.GetAllCustomers(c.Request.Context())
    if err != nil {
        logger.Log.Error("Failed to get customers: ", err)
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    logger.Log.Infof("%d customers retrieved", len(customers))
    c.JSON(http.StatusOK, customers)
}

func (h *CustomerHandler) UpdateCustomer(c *gin.Context) {
    id := c.Param("id")
    logger.Log.Infof("UpdateCustomer endpoint called for id: %s", id)
    var customer domain.Customer
    if err := c.ShouldBindJSON(&customer); err != nil {
        logger.Log.Error("Failed to bind JSON: ", err)
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    uuidVal, uuidErr := domain.ParseUUID(id)
    if uuidErr != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid UUID"})
        return
    }
    customer.ID = uuidVal
    if err := h.usecase.UpdateCustomer(c.Request.Context(), &customer); err != nil {
        logger.Log.Error("Failed to update customer: ", err)
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    logger.Log.Info("Customer updated: ", customer.ID)
    c.JSON(http.StatusOK, customer)
}

func (h *CustomerHandler) DeleteCustomer(c *gin.Context) {
    id := c.Param("id")
    logger.Log.Infof("DeleteCustomer endpoint called for id: %s", id)
    if err := h.usecase.DeleteCustomer(c.Request.Context(), id); err != nil {
        logger.Log.Error("Failed to delete customer: ", err)
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    logger.Log.Info("Customer deleted: ", id)
    c.JSON(http.StatusNoContent, nil)
}
