package validation

import (
	"regexp"
	"strings"
	"github.com/samObot19/salary-advance-loan-service/internal/domain"
)

// CustomerValidator provides validation functions for customer data
type CustomerValidator struct{}

// NewCustomerValidator creates a new customer validator
func NewCustomerValidator() *CustomerValidator {
	return &CustomerValidator{}
}

// ValidateAccountNumber validates account number format
func (v *CustomerValidator) ValidateAccountNumber(accountNo string) error {
	// Check if account number is exactly 13 digits
	matched, err := regexp.MatchString(`^\d{13}$`, accountNo)
	if err != nil {
		return err
	}
	if !matched {
		return &ValidationError{
			Field:   "accountNo",
			Message: "account number must be exactly 13 digits",
		}
	}
	return nil
}

// ValidateCustomerName validates customer name
func (v *CustomerValidator) ValidateCustomerName(name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return &ValidationError{
			Field:   "customerName",
			Message: "customer name cannot be empty",
		}
	}
	if len(name) < 2 {
		return &ValidationError{
			Field:   "customerName",
			Message: "customer name must be at least 2 characters long",
		}
	}
	if len(name) > 255 {
		return &ValidationError{
			Field:   "customerName",
			Message: "customer name cannot exceed 255 characters",
		}
	}
	return nil
}

// ValidateMobile validates mobile number format
func (v *CustomerValidator) ValidateMobile(mobile string) error {
	if mobile == "" {
		return nil // Mobile is optional
	}
	
	// Check if mobile number contains only digits and is reasonable length
	matched, err := regexp.MatchString(`^\d{10,15}$`, mobile)
	if err != nil {
		return err
	}
	if !matched {
		return &ValidationError{
			Field:   "mobile",
			Message: "mobile number must contain only digits and be 10-15 characters long",
		}
	}
	return nil
}

// ValidateCustomer validates a complete customer record
func (v *CustomerValidator) ValidateCustomer(customer *domain.Customer) []ValidationError {
	var errors []ValidationError

	// Validate customer name
	if err := v.ValidateCustomerName(customer.CustomerName); err != nil {
		if validationErr, ok := err.(*ValidationError); ok {
			errors = append(errors, *validationErr)
		}
	}

	// Validate account number
	if err := v.ValidateAccountNumber(customer.AccountNo); err != nil {
		if validationErr, ok := err.(*ValidationError); ok {
			errors = append(errors, *validationErr)
		}
	}

	// Validate mobile
	if err := v.ValidateMobile(customer.Mobile); err != nil {
		if validationErr, ok := err.(*ValidationError); ok {
			errors = append(errors, *validationErr)
		}
	}

	// Validate balance
	if customer.CustomerBalance < 0 {
		errors = append(errors, ValidationError{
			Field:   "customerBalance",
			Message: "customer balance cannot be negative",
		})
	}

	return errors
}

// ValidateCustomerBatch validates a batch of customers
func (v *CustomerValidator) ValidateCustomerBatch(customers []domain.Customer) map[int][]ValidationError {
	results := make(map[int][]ValidationError)
	
	for i, customer := range customers {
		errors := v.ValidateCustomer(&customer)
		if len(errors) > 0 {
			results[i] = errors
		}
	}
	
	return results
}

// ValidationError represents a validation error
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// Error implements the error interface
func (e *ValidationError) Error() string {
	return e.Message
}

// ValidationErrors represents multiple validation errors
type ValidationErrors struct {
	Errors []ValidationError `json:"errors"`
}

// Error implements the error interface
func (e *ValidationErrors) Error() string {
	if len(e.Errors) == 0 {
		return "no validation errors"
	}
	return "validation failed"
}

// Add adds a validation error
func (e *ValidationErrors) Add(field, message string) {
	e.Errors = append(e.Errors, ValidationError{
		Field:   field,
		Message: message,
	})
}

// HasErrors returns true if there are validation errors
func (e *ValidationErrors) HasErrors() bool {
	return len(e.Errors) > 0
}
