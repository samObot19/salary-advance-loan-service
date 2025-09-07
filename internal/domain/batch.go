package domain

import (
	"database/sql/driver"
	"fmt"
	"strings"
	"time"
	"github.com/google/uuid"
)

// StringArray is a custom type for handling PostgreSQL text[] arrays
type StringArray []string

// Value implements the driver.Valuer interface for database storage
func (s StringArray) Value() (driver.Value, error) {
	if len(s) == 0 {
		return "{}", nil
	}
	return fmt.Sprintf("{%s}", strings.Join(s, ",")), nil
}

// Scan implements the sql.Scanner interface for database retrieval
func (s *StringArray) Scan(value interface{}) error {
	if value == nil {
		*s = StringArray{}
		return nil
	}
	
	switch v := value.(type) {
	case string:
		// Remove curly braces and split by comma
		cleaned := strings.Trim(v, "{}")
		if cleaned == "" {
			*s = StringArray{}
			return nil
		}
		*s = StringArray(strings.Split(cleaned, ","))
		return nil
	case []byte:
		return s.Scan(string(v))
	default:
		return fmt.Errorf("cannot scan %T into StringArray", value)
	}
}

// Batch represents a batch of customer records for processing
type Batch struct {
	ID          uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	BatchNumber int       `gorm:"not null" json:"batchNumber"`
	Status      string    `gorm:"size:50;not null" json:"status"` // pending, processing, completed, failed
	TotalRecords int     `gorm:"not null" json:"totalRecords"`
	ValidRecords int     `gorm:"not null" json:"validRecords"`
	InvalidRecords int   `gorm:"not null" json:"invalidRecords"`
	ProcessedBy string   `gorm:"size:100" json:"processedBy"`
	CreatedAt   time.Time `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt   time.Time `gorm:"autoUpdateTime" json:"updatedAt"`
	
	ValidationResults []ValidationResult `gorm:"foreignKey:BatchID;constraint:OnDelete:CASCADE" json:"validationResults,omitempty"`
}

// BatchProcessingRequest represents the request to process customer batches
type BatchProcessingRequest struct {
	CanonicalCustomers []Customer `json:"canonicalCustomers"`
	SampleCustomers    []Customer `json:"sampleCustomers"`
	Transactions       []Transaction `json:"transactions"`
}

// BatchProcessingResponse represents the response from batch processing
type BatchProcessingResponse struct {
	Batches            []Batch            `json:"batches"`
	ValidationResults  []ValidationResult `json:"validationResults"`
	Summary            BatchSummary       `json:"summary"`
}

// BatchSummary provides a summary of batch processing results
type BatchSummary struct {
	TotalBatches       int `json:"totalBatches"`
	TotalRecords       int `json:"totalRecords"`
	ValidRecords       int `json:"validRecords"`
	InvalidRecords     int `json:"invalidRecords"`
	SuccessRate        float64 `json:"successRate"`
	ProcessingTime     time.Duration `json:"processingTime"`
}

// ValidationResult represents the result of validating a customer record
type ValidationResult struct {
	ID              uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	BatchID         uuid.UUID `gorm:"type:uuid;not null" json:"batchId"`
	RecordIndex     string    `gorm:"size:50;not null" json:"recordIndex"`
	Verified        bool      `gorm:"not null" json:"verified"`
	Errors          StringArray `gorm:"type:text[]" json:"errors"`
	NormalizedRecord *Customer `gorm:"type:jsonb" json:"normalizedRecord,omitempty"`
	CreatedAt       time.Time `gorm:"autoCreateTime" json:"createdAt"`
	
	Batch           Batch     `gorm:"foreignKey:BatchID;references:ID;constraint:OnDelete:CASCADE" json:"-"`
}

// Error implements the error interface for ValidationResult
func (v *ValidationResult) Error() string {
	return "validation failed: " + strings.Join([]string(v.Errors), ", ")
}

// CreateBatchesFromCustomers splits customers into 5 batches as per requirements
func CreateBatchesFromCustomers(customers []Customer) []Batch {
	batches := make([]Batch, 5)
	
	// Split into 5 batches of 10 records each
	for i := 0; i < 5; i++ {
		startIdx := i * 10
		endIdx := startIdx + 10
		if endIdx > len(customers) {
			endIdx = len(customers)
		}
		
		batchCustomers := customers[startIdx:endIdx]
		
		batches[i] = Batch{
			ID:            uuid.New(),
			BatchNumber:   i + 1,
			Status:        "pending",
			TotalRecords:  len(batchCustomers),
			ValidRecords:  0, // Will be calculated during processing
			InvalidRecords: 0, // Will be calculated during processing
			CreatedAt:     time.Now(),
			UpdatedAt:     time.Now(),
		}
		
		// Add intentional errors to batches 4 and 5 as per requirements
		if i == 3 { // Batch 4 - one record with invalid name
			// This will be handled during validation
		} else if i == 4 { // Batch 5 - one record with invalid account number
			// This will be handled during validation
		}
	}
	
	return batches
}
