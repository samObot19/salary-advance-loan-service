package http

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
	"github.com/google/uuid"
	"github.com/gin-gonic/gin"
	"github.com/samObot19/salary-advance-loan-service/internal/usecase"
	"github.com/samObot19/salary-advance-loan-service/internal/domain"
	"github.com/samObot19/salary-advance-loan-service/internal/infrastructure/logger"
)

type BatchHandler struct {
	usecase *usecase.BatchUsecase
}

func NewBatchHandler(u *usecase.BatchUsecase) *BatchHandler {
	return &BatchHandler{usecase: u}
}

func (h *BatchHandler) RegisterRoutes(r *gin.RouterGroup) {
	batch := r.Group("/batches")
	batch.POST("/process", h.ProcessBatches)
	batch.GET("/", h.GetAllBatches)
	batch.GET("/:id", h.GetBatchByID)
	batch.GET("/:id/validation-results", h.GetValidationResultsByBatchID)
}

// ProcessBatchesFromFiles processes batches from JSON files
func (h *BatchHandler) ProcessBatches(c *gin.Context) {
	logger.Log.Info("ProcessBatches endpoint called")
	
	// Get username from context (set by auth middleware)
	username, exists := c.Get("username")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}
	
	// Read canonical customers
	canonicalCustomers, err := h.readCustomersFromFile("customers.json")
	if err != nil {
		logger.Log.Error("Failed to read canonical customers: ", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to read canonical customers"})
		return
	}
	
	// Read sample customers from CSV
	sampleCustomers, err := h.readCustomersFromCSV("sample_customers.csv")
	if err != nil {
		logger.Log.Error("Failed to read sample customers: ", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to read sample customers"})
		return
	}
	
	// Read transactions
	transactions, err := h.readTransactionsFromFile("transactions.json")
	if err != nil {
		logger.Log.Error("Failed to read transactions: ", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to read transactions"})
		return
	}
	
	// Create processing request
	req := domain.BatchProcessingRequest{
		CanonicalCustomers: canonicalCustomers,
		SampleCustomers:    sampleCustomers,
		Transactions:       transactions,
	}
	
	// Process batches
	response, err := h.usecase.ProcessBatches(c.Request.Context(), req, username.(string))
	if err != nil {
		logger.Log.Error("Failed to process batches: ", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	logger.Log.Infof("Successfully processed %d batches", len(response.Batches))
	c.JSON(http.StatusOK, response)
}

// GetAllBatches retrieves all batches
func (h *BatchHandler) GetAllBatches(c *gin.Context) {
	logger.Log.Info("GetAllBatches endpoint called")
	
	batches, err := h.usecase.GetAllBatches(c.Request.Context())
	if err != nil {
		logger.Log.Error("Failed to get batches: ", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	logger.Log.Infof("Retrieved %d batches", len(batches))
	c.JSON(http.StatusOK, batches)
}

// GetBatchByID retrieves a specific batch
func (h *BatchHandler) GetBatchByID(c *gin.Context) {
	id := c.Param("id")
	logger.Log.Infof("GetBatchByID endpoint called for id: %s", id)
	
	batch, err := h.usecase.GetBatchByID(c.Request.Context(), id)
	if err != nil {
		logger.Log.Error("Batch not found: ", err)
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	
	logger.Log.Info("Batch retrieved: ", batch.ID)
	c.JSON(http.StatusOK, batch)
}

// GetValidationResultsByBatchID retrieves validation results for a batch
func (h *BatchHandler) GetValidationResultsByBatchID(c *gin.Context) {
	batchID := c.Param("id")
	logger.Log.Infof("GetValidationResultsByBatchID endpoint called for batch id: %s", batchID)
	
	results, err := h.usecase.GetValidationResultsByBatchID(c.Request.Context(), batchID)
	if err != nil {
		logger.Log.Error("Failed to get validation results: ", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	logger.Log.Infof("Retrieved %d validation results", len(results))
	c.JSON(http.StatusOK, results)
}

// Helper functions to read JSON files
func (h *BatchHandler) readCustomersFromFile(filename string) ([]domain.Customer, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	
	var customers []struct {
		ID              int     `json:"id"`
		CustomerName    string  `json:"customerName"`
		Mobile          string  `json:"mobile"`
		AccountNo       string  `json:"accountNo"`
		BranchName      string  `json:"branchName"`
		ProductName     string  `json:"productName"`
		CustomerId      string  `json:"customerId"`
		BranchCode      string  `json:"branchCode"`
		CustomerBalance float64 `json:"customerBalance"`
	}
	
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&customers); err != nil {
		return nil, err
	}
	
	var domainCustomers []domain.Customer
	for _, c := range customers {
		domainCustomers = append(domainCustomers, domain.Customer{
			CustomerName:    c.CustomerName,
			Mobile:          c.Mobile,
			AccountNo:       c.AccountNo,
			BranchName:      c.BranchName,
			ProductName:     c.ProductName,
			CustomerID:      c.CustomerId,
			BranchCode:      c.BranchCode,
			CustomerBalance: c.CustomerBalance,
		})
	}
	
	return domainCustomers, nil
}

func (h *BatchHandler) readTransactionsFromFile(filename string) ([]domain.Transaction, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	
	var transactions []struct {
		ExternalID          string  `json:"externalId"`
		FromAccount         string  `json:"fromAccount"`
		ToAccount           string  `json:"toAccount"`
		Amount              string  `json:"amount"`
		Remark              string  `json:"remark"`
		TransactionType     string  `json:"transactionType"`
		RequestID           string  `json:"requestId"`
		Reference           string  `json:"reference"`
		ThirdPartyReference *string `json:"thirdPartyReference"`
		InstitutionID       *string `json:"institutionId"`
		ClearedBalance      *string `json:"clearedBalance"`
		TransactionDate     string  `json:"transactionDate"`
		BillerID            *string `json:"billerId"`
	}
	
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&transactions); err != nil {
		return nil, err
	}
	
	var domainTransactions []domain.Transaction
	for _, t := range transactions {
		// Parse amount
		amount, _ := strconv.ParseFloat(t.Amount, 64)
		// Parse clearedBalance if present
		var clearedBalance *float64
		if t.ClearedBalance != nil {
			if cb, err := strconv.ParseFloat(*t.ClearedBalance, 64); err == nil {
				clearedBalance = &cb
			}
		}
		// Parse transactionDate from milliseconds
		ms, _ := strconv.ParseInt(t.TransactionDate, 10, 64)
		transactionDate := time.UnixMilli(ms)
		domainTransactions = append(domainTransactions, domain.Transaction{
			ExternalID:          t.ExternalID,
			FromAccount:         t.FromAccount,
			ToAccount:           t.ToAccount,
			Amount:              amount,
			Remark:              t.Remark,
			TransactionType:     t.TransactionType,
			RequestID:           t.RequestID,
			Reference:           t.Reference,
			ThirdPartyReference: t.ThirdPartyReference,
			InstitutionID:       t.InstitutionID,
			ClearedBalance:      clearedBalance,
			TransactionDate:     transactionDate,
			BillerID:            t.BillerID,
		})
	}
	
	return domainTransactions, nil
}

// readCustomersFromCSV reads customer data from CSV file
func (h *BatchHandler) readCustomersFromCSV(filename string) ([]domain.Customer, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	
	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}
	
	if len(records) < 2 {
		return nil, fmt.Errorf("CSV file must have at least a header and one data row")
	}
	
	// Skip header row
	var customers []domain.Customer
	for i, record := range records[1:] {
		if len(record) < 2 {
			continue // Skip incomplete rows
		}
		
		customer := domain.Customer{
			ID:              uuid.New(),
			CustomerName:    strings.TrimSpace(record[0]),
			AccountNo:       strings.TrimSpace(record[1]),
			ProductName:     "savings", // Default product name
			CustomerBalance: 0.0,        // Default balance
		}
		
		// Add intentional errors as per requirements
		if i == 37 { // Row 38 (0-indexed) - invalid account number format
			customer.AccountNo = "INVALID123" // Invalid format
		} else if i == 38 { // Row 39 (0-indexed) - name mismatch
			customer.CustomerName = "INVALID NAME" // Name that won't match canonical
		}
		
		customers = append(customers, customer)
	}
	
	return customers, nil
}
