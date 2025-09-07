package http

import (
	"net/http"
	"github.com/gin-gonic/gin"
	"github.com/samObot19/salary-advance-loan-service/internal/usecase"
	"github.com/samObot19/salary-advance-loan-service/internal/domain"
	"github.com/samObot19/salary-advance-loan-service/internal/infrastructure/logger"
)

type TransactionHandler struct {
	usecase *usecase.TransactionUsecase
}

func NewTransactionHandler(u *usecase.TransactionUsecase) *TransactionHandler {
	return &TransactionHandler{usecase: u}
}

func (h *TransactionHandler) RegisterRoutes(r *gin.RouterGroup) {
	tx := r.Group("/transactions")
	tx.POST("/", h.CreateTransaction)
	tx.GET("/:id", h.GetTransactionByID)
	tx.GET("/", h.GetAllTransactions)
	tx.PUT("/:id", h.UpdateTransaction)
	tx.DELETE("/:id", h.DeleteTransaction)
	tx.POST("/transfer", h.TransferFunds)
}

func (h *TransactionHandler) CreateTransaction(c *gin.Context) {
	var tx domain.Transaction
	logger.Log.Info("CreateTransaction endpoint called")
	if err := c.ShouldBindJSON(&tx); err != nil {
		logger.Log.Error("Failed to bind JSON: ", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.usecase.CreateTransaction(c.Request.Context(), &tx); err != nil {
		logger.Log.Error("Failed to create transaction: ", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	logger.Log.Info("Transaction created: ", tx.ID)
	c.JSON(http.StatusCreated, tx)
}

func (h *TransactionHandler) GetTransactionByID(c *gin.Context) {
	id := c.Param("id")
	logger.Log.Infof("GetTransactionByID endpoint called for id: %s", id)
	tx, err := h.usecase.GetTransactionByID(c.Request.Context(), id)
	if err != nil {
		logger.Log.Error("Transaction not found: ", err)
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	logger.Log.Info("Transaction retrieved: ", tx.ID)
	c.JSON(http.StatusOK, tx)
}

func (h *TransactionHandler) GetAllTransactions(c *gin.Context) {
	logger.Log.Info("GetAllTransactions endpoint called")
	txs, err := h.usecase.GetAllTransactions(c.Request.Context())
	if err != nil {
		logger.Log.Error("Failed to get transactions: ", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	logger.Log.Infof("%d transactions retrieved", len(txs))
	c.JSON(http.StatusOK, txs)
}

func (h *TransactionHandler) UpdateTransaction(c *gin.Context) {
	id := c.Param("id")
	logger.Log.Infof("UpdateTransaction endpoint called for id: %s", id)
	var tx domain.Transaction
	if err := c.ShouldBindJSON(&tx); err != nil {
		logger.Log.Error("Failed to bind JSON: ", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	uuidVal, uuidErr := domain.ParseUUID(id)
	if uuidErr != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid UUID"})
		return
	}
	tx.ID = uuidVal
	if err := h.usecase.UpdateTransaction(c.Request.Context(), &tx); err != nil {
		logger.Log.Error("Failed to update transaction: ", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	logger.Log.Info("Transaction updated: ", tx.ID)
	c.JSON(http.StatusOK, tx)
}

func (h *TransactionHandler) DeleteTransaction(c *gin.Context) {
	id := c.Param("id")
	logger.Log.Infof("DeleteTransaction endpoint called for id: %s", id)
	if err := h.usecase.DeleteTransaction(c.Request.Context(), id); err != nil {
		logger.Log.Error("Failed to delete transaction: ", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	logger.Log.Info("Transaction deleted: ", id)
	c.JSON(http.StatusNoContent, nil)
}

func (h *TransactionHandler) TransferFunds(c *gin.Context) {
	var req struct {
		FromAccount     string  `json:"from_account" binding:"required"`
		ToAccount       string  `json:"to_account" binding:"required"`
		Amount          float64 `json:"amount" binding:"required,gt=0"`
		Remark          string  `json:"remark"`
		TransactionType string  `json:"transaction_type"`
	}
	logger.Log.Info("TransferFunds endpoint called")
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Log.Error("Failed to bind JSON: ", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tx, err := h.usecase.TransferFunds(
		c.Request.Context(),
		req.FromAccount,
		req.ToAccount,
		req.Amount,
		req.Remark,
		req.TransactionType,
	)
	if err != nil {
		logger.Log.Error("Failed to transfer funds: ", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	logger.Log.Infof("Funds transferred from %s to %s: %f", req.FromAccount, req.ToAccount, req.Amount)
	c.JSON(http.StatusOK, tx)
}