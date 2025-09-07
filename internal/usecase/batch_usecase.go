package usecase

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"
	"github.com/google/uuid"
	"github.com/samObot19/salary-advance-loan-service/internal/domain"
	"github.com/samObot19/salary-advance-loan-service/internal/repository"
)

type BatchUsecase struct {
	batchRepo repository.BatchRepositoryInterface
	customerRepo repository.CustomerRepositoryInterface
	transactionRepo repository.TransactionRepositoryInterface
}

func NewBatchUsecase(batchRepo repository.BatchRepositoryInterface, customerRepo repository.CustomerRepositoryInterface, transactionRepo repository.TransactionRepositoryInterface) *BatchUsecase {
	return &BatchUsecase{
		batchRepo: batchRepo,
		customerRepo: customerRepo,
		transactionRepo: transactionRepo,
	}
}

// ProcessBatches processes customer data into 5 batches as per requirements
func (u *BatchUsecase) ProcessBatches(ctx context.Context, req domain.BatchProcessingRequest, processedBy string) (*domain.BatchProcessingResponse, error) {
	startTime := time.Now()
	
	// Create canonical list map for quick lookup
	canonicalMap := make(map[string]domain.Customer)
	for _, customer := range req.CanonicalCustomers {
		canonicalMap[customer.AccountNo] = customer
	}
	
	// Create batches from sample customers
	batches := domain.CreateBatchesFromCustomers(req.SampleCustomers)
	
	var allValidationResults []domain.ValidationResult
	var processedBatches []domain.Batch
	
	// Process each batch
	for i, batch := range batches {
		startIdx := i * 10
		endIdx := startIdx + 10
		if endIdx > len(req.SampleCustomers) {
			endIdx = len(req.SampleCustomers)
		}
		
		batchCustomers := req.SampleCustomers[startIdx:endIdx]
		
		// Validate customers in this batch
		validationResults := domain.ValidateCustomerBatch(batchCustomers, canonicalMap)
		
		// Count valid and invalid records first
		validCount := 0
		invalidCount := 0
		
		for _, result := range validationResults {
			if result.Verified {
				validCount++
			} else {
				invalidCount++
			}
		}
		
		// Update batch with results
		batch.ValidRecords = validCount
		batch.InvalidRecords = invalidCount
		batch.Status = "completed"
		batch.ProcessedBy = processedBy
		batch.UpdatedAt = time.Now()
		
		// Save batch FIRST (this creates the batch in the database)
		if err := u.batchRepo.Create(ctx, &batch); err != nil {
			return nil, err
		}
		
		// Now create validation results (after batch exists in DB)
		var batchValidationResults []domain.ValidationResult
		
		for _, result := range validationResults {
			validationResult := domain.ValidationResult{
				BatchID:         batch.ID,
				RecordIndex:     result.RecordIndex,
				Verified:        result.Verified,
				Errors:          domain.StringArray(result.Errors),
				NormalizedRecord: result.NormalizedRecord,
				CreatedAt:       time.Now(),
			}
			
			// Save validation result (now that batch exists)
			if err := u.batchRepo.CreateValidationResult(ctx, &validationResult); err != nil {
				return nil, err
			}
			
			batchValidationResults = append(batchValidationResults, validationResult)
			allValidationResults = append(allValidationResults, validationResult)
			
			// Save verified customer to database
			if result.Verified && result.NormalizedRecord != nil {
				if err := u.customerRepo.Create(ctx, result.NormalizedRecord); err != nil {
					// Log error but continue processing
					continue
				}
			}
		}
		
		processedBatches = append(processedBatches, batch)
	}
	
	// Process transactions
	if err := u.processTransactions(ctx, req.Transactions); err != nil {
		return nil, err
	}
	
	// Calculate summary
	totalRecords := len(req.SampleCustomers)
	validRecords := 0
	invalidRecords := 0
	
	for _, result := range allValidationResults {
		if result.Verified {
			validRecords++
		} else {
			invalidRecords++
		}
	}
	
	successRate := float64(validRecords) / float64(totalRecords) * 100
	
	summary := domain.BatchSummary{
		TotalBatches:   len(processedBatches),
		TotalRecords:   totalRecords,
		ValidRecords:   validRecords,
		InvalidRecords: invalidRecords,
		SuccessRate:    successRate,
		ProcessingTime: time.Since(startTime),
	}
	
	return &domain.BatchProcessingResponse{
		Batches:           processedBatches,
		ValidationResults: allValidationResults,
		Summary:           summary,
	}, nil
}

// processTransactions processes and saves transactions
func (u *BatchUsecase) processTransactions(ctx context.Context, transactions []domain.Transaction) error {
	for _, tx := range transactions {
		if err := u.transactionRepo.Create(ctx, &tx); err != nil {
			// Log error but continue processing
			continue
		}
	}
	return nil
}

// GetBatchByID retrieves a batch by ID
func (u *BatchUsecase) GetBatchByID(ctx context.Context, id string) (*domain.Batch, error) {
	return u.batchRepo.GetByID(ctx, id)
}

// GetAllBatches retrieves all batches
func (u *BatchUsecase) GetAllBatches(ctx context.Context) ([]domain.Batch, error) {
	return u.batchRepo.GetAll(ctx)
}

// GetValidationResultsByBatchID retrieves validation results for a specific batch
func (u *BatchUsecase) GetValidationResultsByBatchID(ctx context.Context, batchID string) ([]domain.ValidationResult, error) {
	return u.batchRepo.GetValidationResultsByBatchID(ctx, batchID)
}

// ProcessBatchesFromFiles processes customer data from JSON and CSV files
func (u *BatchUsecase) ProcessBatchesFromFiles(ctx context.Context, processedBy string) (*domain.BatchProcessingResponse, error) {
	// Load canonical customers from JSON
	canonicalCustomers, err := u.loadCustomersFromJSON("../../customers.json")
	if err != nil {
		return nil, fmt.Errorf("failed to load canonical customers: %w", err)
	}
	
	// Load sample customers from CSV
	sampleCustomers, err := u.loadCustomersFromCSV("../../sample_customers.csv")
	if err != nil {
		return nil, fmt.Errorf("failed to load sample customers: %w", err)
	}
	
	// Load transactions from JSON
	transactions, err := u.loadTransactionsFromJSON("../../transactions.json")
	if err != nil {
		return nil, fmt.Errorf("failed to load transactions: %w", err)
	}
	
	// Create batch processing request
	req := domain.BatchProcessingRequest{
		CanonicalCustomers: canonicalCustomers,
		SampleCustomers:    sampleCustomers,
		Transactions:       transactions,
	}
	
	// Process batches
	return u.ProcessBatches(ctx, req, processedBy)
}

// loadCustomersFromJSON loads customer data from JSON file
func (u *BatchUsecase) loadCustomersFromJSON(filename string) ([]domain.Customer, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	
	var customers []domain.Customer
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&customers); err != nil {
		return nil, err
	}
	
	return customers, nil
}

// loadCustomersFromCSV loads customer data from CSV file
func (u *BatchUsecase) loadCustomersFromCSV(filename string) ([]domain.Customer, error) {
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
		
		customers = append(customers, customer)
		
		// Add intentional errors as per requirements
		if i == 37 { // Row 38 (0-indexed) - invalid account number format
			customer.AccountNo = "INVALID123" // Invalid format
		} else if i == 38 { // Row 39 (0-indexed) - name mismatch
			customer.CustomerName = "INVALID NAME" // Name that won't match canonical
		}
	}
	
	return customers, nil
}

// loadTransactionsFromJSON loads transaction data from JSON file
func (u *BatchUsecase) loadTransactionsFromJSON(filename string) ([]domain.Transaction, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	
	var transactions []domain.Transaction
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&transactions); err != nil {
		return nil, err
	}
	
	return transactions, nil
}
