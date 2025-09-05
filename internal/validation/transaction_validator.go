package validation

import (
	"time"
	"github.com/samObot19/salary-advance-loan-service/internal/domain"
)

// TransactionValidator provides validation functions for transaction data
type TransactionValidator struct{}

// NewTransactionValidator creates a new transaction validator
func NewTransactionValidator() *TransactionValidator {
	return &TransactionValidator{}
}

// ValidateAmount validates transaction amount
func (v *TransactionValidator) ValidateAmount(amount float64) error {
	if amount <= 0 {
		return &ValidationError{
			Field:   "amount",
			Message: "transaction amount must be greater than 0",
		}
	}
	
	// Check for reasonable maximum amount (e.g., 1 million)
	if amount > 1000000 {
		return &ValidationError{
			Field:   "amount",
			Message: "transaction amount cannot exceed 1,000,000",
		}
	}
	
	return nil
}

// ValidateTransactionDate validates transaction date
func (v *TransactionValidator) ValidateTransactionDate(date time.Time) error {
	now := time.Now()
	
	// Check if date is in the future
	if date.After(now) {
		return &ValidationError{
			Field:   "transactionDate",
			Message: "transaction date cannot be in the future",
		}
	}
	
	// Check if date is too old (e.g., more than 10 years ago)
	tenYearsAgo := now.AddDate(-10, 0, 0)
	if date.Before(tenYearsAgo) {
		return &ValidationError{
			Field:   "transactionDate",
			Message: "transaction date cannot be more than 10 years old",
		}
	}
	
	return nil
}

// ValidateTransactionType validates transaction type
func (v *TransactionValidator) ValidateTransactionType(transactionType string) error {
	if transactionType == "" {
		return &ValidationError{
			Field:   "transactionType",
			Message: "transaction type cannot be empty",
		}
	}
	
	// Define allowed transaction types
	allowedTypes := map[string]bool{
		"DEPOSIT":                    true,
		"WITHDRAWAL":                 true,
		"TRANSFER":                   true,
		"PAYMENT":                    true,
		"REFUND":                     true,
		"FEE":                        true,
		"INTEREST":                   true,
		"SYNTHETIC":                  true,
		"mpesa Transaction":          true,
		"M-PESA Transaction":         true,
		"telebirr Transaction":       true,
		"withInBank Transaction":     true,
		"Bank2Bank Transaction":      true,
		"OtherBank Transaction":      true,
		"Derash Bill Payment":        true,
		"DSTV Payment":               true,
		"YIMULU":                     true,
		"SAFARI AIRTIME":             true,
	}
	
	if !allowedTypes[transactionType] {
		return &ValidationError{
			Field:   "transactionType",
			Message: "invalid transaction type",
		}
	}
	
	return nil
}

// ValidateFromAccount validates from account
func (v *TransactionValidator) ValidateFromAccount(fromAccount string) error {
	if fromAccount == "" {
		return &ValidationError{
			Field:   "fromAccount",
			Message: "from account cannot be empty",
		}
	}
	
	// Basic length validation
	if len(fromAccount) < 5 || len(fromAccount) > 50 {
		return &ValidationError{
			Field:   "fromAccount",
			Message: "from account must be between 5 and 50 characters",
		}
	}
	
	return nil
}

// ValidateTransaction validates a complete transaction record
func (v *TransactionValidator) ValidateTransaction(transaction *domain.Transaction) []ValidationError {
	var errors []ValidationError

	// Validate amount
	if err := v.ValidateAmount(transaction.Amount); err != nil {
		if validationErr, ok := err.(*ValidationError); ok {
			errors = append(errors, *validationErr)
		}
	}

	// Validate transaction date
	if err := v.ValidateTransactionDate(transaction.TransactionDate); err != nil {
		if validationErr, ok := err.(*ValidationError); ok {
			errors = append(errors, *validationErr)
		}
	}

	// Validate transaction type
	if err := v.ValidateTransactionType(transaction.TransactionType); err != nil {
		if validationErr, ok := err.(*ValidationError); ok {
			errors = append(errors, *validationErr)
		}
	}

	// Validate from account
	if err := v.ValidateFromAccount(transaction.FromAccount); err != nil {
		if validationErr, ok := err.(*ValidationError); ok {
			errors = append(errors, *validationErr)
		}
	}

	// Validate external ID
	if transaction.ExternalID == "" {
		errors = append(errors, ValidationError{
			Field:   "externalId",
			Message: "external ID cannot be empty",
		})
	}

	return errors
}

// ValidateTransactionBatch validates a batch of transactions
func (v *TransactionValidator) ValidateTransactionBatch(transactions []domain.Transaction) map[int][]ValidationError {
	results := make(map[int][]ValidationError)
	
	for i, transaction := range transactions {
		errors := v.ValidateTransaction(&transaction)
		if len(errors) > 0 {
			results[i] = errors
		}
	}
	
	return results
}
