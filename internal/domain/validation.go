package domain

import (
	"strings"
	"regexp"
	"fmt"
)

// EnhancedValidationResult holds the result of validating a customer record with more details
type EnhancedValidationResult struct {
	RecordIndex      string      `json:"record_index"`
	Verified         bool        `json:"verified"`
	Errors           []string    `json:"errors"`
	NormalizedRecord *Customer   `json:"normalized_record,omitempty"`
	ValidationType   string      `json:"validation_type"` // account_format, name_match, both
	CanonicalMatch   bool        `json:"canonical_match"`
}

func (v *EnhancedValidationResult) Error() string {
	return "validation failed: " + strings.Join(v.Errors, ", ")
}

// ValidateCustomerEnhanced checks if the customer record matches the canonical list and account number format.
// This is the enhanced version that provides detailed validation results.
func ValidateCustomerEnhanced(sample Customer, canonicalList map[string]Customer) EnhancedValidationResult {
	errors := []string{}
	normalized := sample
	verified := true
	validationType := "both"
	canonicalMatch := true

	// Normalize name for comparison
	sampleName := strings.TrimSpace(strings.ToLower(sample.CustomerName))
	canonical, exists := canonicalList[sample.AccountNo]
	canonicalName := ""
	if exists {
		canonicalName = strings.TrimSpace(strings.ToLower(canonical.CustomerName))
	}

	// Validate account number format (13 digits)
	accountFormatValid := true
	matched, _ := regexp.MatchString(`^\d{13}$`, sample.AccountNo)
	if !matched {
		errors = append(errors, "account number does not match format (must be 13 digits)")
		verified = false
		accountFormatValid = false
		validationType = "account_format"
	}

	// Validate name match
	nameMatchValid := true
	if !exists || sampleName != canonicalName {
		if !exists {
			errors = append(errors, "account number not found in canonical list")
		} else {
			errors = append(errors, fmt.Sprintf("name does not match canonical list: expected '%s', got '%s'", canonicalName, sampleName))
		}
		verified = false
		nameMatchValid = false
		canonicalMatch = false
		if validationType == "both" {
			validationType = "name_match"
		}
	}

	// If both validations failed, update validation type
	if !accountFormatValid && !nameMatchValid {
		validationType = "both"
	}

	// Only return normalized record if verified
	var normalizedRecord *Customer
	if verified {
		normalizedRecord = &normalized
	}

	return EnhancedValidationResult{
		RecordIndex:      sample.ID.String(),
		Verified:         verified,
		Errors:           errors,
		NormalizedRecord: normalizedRecord,
		ValidationType:   validationType,
		CanonicalMatch:   canonicalMatch,
	}
}

// ValidateCustomerBatch processes a batch of customers and returns validation results
func ValidateCustomerBatch(customers []Customer, canonicalList map[string]Customer) []EnhancedValidationResult {
	results := make([]EnhancedValidationResult, len(customers))
	
	for i, customer := range customers {
		results[i] = ValidateCustomerEnhanced(customer, canonicalList)
	}
	
	return results
}

// Legacy function for backward compatibility
func ValidateCustomer(sample Customer, canonicalList map[string]Customer) ValidationResult {
	enhanced := ValidateCustomerEnhanced(sample, canonicalList)
	return ValidationResult{
		RecordIndex:      enhanced.RecordIndex,
		Verified:         enhanced.Verified,
		Errors:           enhanced.Errors,
		NormalizedRecord: enhanced.NormalizedRecord,
	}
}
