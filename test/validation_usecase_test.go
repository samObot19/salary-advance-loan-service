package test

import (
	"testing"
	"github.com/samObot19/salary-advance-loan-service/internal/domain"
	"github.com/stretchr/testify/assert"
)

func TestValidateCustomerEnhanced(t *testing.T) {
	// Create canonical customer list
	canonicalList := map[string]domain.Customer{
		"1050001035901": {
			CustomerName: "MEHADI ALIYE MOHAMMED",
			AccountNo:    "1050001035901",
			Mobile:       "0911244913",
		},
		"1050001032701": {
			CustomerName: "USMAN AHMED UMER",
			AccountNo:    "1050001032701",
			Mobile:       "0987334171",
		},
	}

	tests := []struct {
		name           string
		sampleCustomer domain.Customer
		expectedResult domain.EnhancedValidationResult
	}{
		{
			name: "valid customer - exact match",
			sampleCustomer: domain.Customer{
				CustomerName: "MEHADI ALIYE MOHAMMED",
				AccountNo:    "1050001035901",
				Mobile:       "0911244913",
			},
			expectedResult: domain.EnhancedValidationResult{
				Verified:       true,
				ValidationType: "both",
				CanonicalMatch: true,
				Errors:         []string{},
			},
		},
		{
			name: "valid customer - case insensitive name",
			sampleCustomer: domain.Customer{
				CustomerName: "mehadi aliye mohammed",
				AccountNo:    "1050001035901",
				Mobile:       "0911244913",
			},
			expectedResult: domain.EnhancedValidationResult{
				Verified:       true,
				ValidationType: "both",
				CanonicalMatch: true,
				Errors:         []string{},
			},
		},
		{
			name: "invalid customer - wrong name",
			sampleCustomer: domain.Customer{
				CustomerName: "WRONG NAME FOR TESTING",
				AccountNo:    "1050001035901",
				Mobile:       "0911244913",
			},
			expectedResult: domain.EnhancedValidationResult{
				Verified:       false,
				ValidationType: "name_match",
				CanonicalMatch: false,
				Errors:         []string{"name does not match canonical list: expected 'mehadi aliye mohammed', got 'wrong name for testing'"},
			},
		},
		{
			name: "invalid customer - wrong account number format",
			sampleCustomer: domain.Customer{
				CustomerName: "USMAN AHMED UMER",
				AccountNo:    "INVALID_ACCOUNT_NUMBER",
				Mobile:       "0987334171",
			},
			expectedResult: domain.EnhancedValidationResult{
				Verified:       false,
				ValidationType: "account_format",
				CanonicalMatch: false,
				Errors:         []string{"account number does not match format (must be 13 digits)"},
			},
		},
		{
			name: "invalid customer - both name and account number wrong",
			sampleCustomer: domain.Customer{
				CustomerName: "WRONG NAME",
				AccountNo:    "INVALID_ACCOUNT",
				Mobile:       "0919999999",
			},
			expectedResult: domain.EnhancedValidationResult{
				Verified:       false,
				ValidationType: "both",
				CanonicalMatch: false,
				Errors:         []string{"account number does not match format (must be 13 digits)", "account number not found in canonical list"},
			},
		},
		{
			name: "invalid customer - account number not in canonical list",
			sampleCustomer: domain.Customer{
				CustomerName: "UNKNOWN CUSTOMER",
				AccountNo:    "9999999999999",
				Mobile:       "0919999999",
			},
			expectedResult: domain.EnhancedValidationResult{
				Verified:       false,
				ValidationType: "name_match",
				CanonicalMatch: false,
				Errors:         []string{"account number not found in canonical list"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := domain.ValidateCustomerEnhanced(tt.sampleCustomer, canonicalList)

			assert.Equal(t, tt.expectedResult.Verified, result.Verified)
			assert.Equal(t, tt.expectedResult.ValidationType, result.ValidationType)
			assert.Equal(t, tt.expectedResult.CanonicalMatch, result.CanonicalMatch)
			assert.Equal(t, len(tt.expectedResult.Errors), len(result.Errors))

			// Check if normalized record is present only when verified
			if tt.expectedResult.Verified {
				assert.NotNil(t, result.NormalizedRecord)
				assert.Equal(t, tt.sampleCustomer.AccountNo, result.NormalizedRecord.AccountNo)
			} else {
				assert.Nil(t, result.NormalizedRecord)
			}
		})
	}
}

func TestValidateCustomerBatch(t *testing.T) {
	// Create canonical customer list
	canonicalList := map[string]domain.Customer{
		"1050001035901": {
			CustomerName: "MEHADI ALIYE MOHAMMED",
			AccountNo:    "1050001035901",
			Mobile:       "0911244913",
		},
		"1050001032701": {
			CustomerName: "USMAN AHMED UMER",
			AccountNo:    "1050001032701",
			Mobile:       "0987334171",
		},
	}

	// Create test batch
	customers := []domain.Customer{
		{
			CustomerName: "MEHADI ALIYE MOHAMMED",
			AccountNo:    "1050001035901",
			Mobile:       "0911244913",
		},
		{
			CustomerName: "WRONG NAME",
			AccountNo:    "1050001032701",
			Mobile:       "0987334171",
		},
		{
			CustomerName: "USMAN AHMED UMER",
			AccountNo:    "INVALID_ACCOUNT",
			Mobile:       "0987334171",
		},
	}

	results := domain.ValidateCustomerBatch(customers, canonicalList)

	assert.Len(t, results, 3)

	// First customer should be valid
	assert.True(t, results[0].Verified)
	assert.Equal(t, "both", results[0].ValidationType)
	assert.Empty(t, results[0].Errors)

	// Second customer should have name mismatch
	assert.False(t, results[1].Verified)
	assert.Equal(t, "name_match", results[1].ValidationType)
	assert.NotEmpty(t, results[1].Errors)

	// Third customer should have account format error
	assert.False(t, results[2].Verified)
	assert.Equal(t, "account_format", results[2].ValidationType)
	assert.NotEmpty(t, results[2].Errors)
}

func TestCreateBatchesFromCustomers(t *testing.T) {
	// Create 52 customers (50 valid + 2 with intentional errors)
	customers := make([]domain.Customer, 52)
	for i := 0; i < 50; i++ {
		customers[i] = domain.Customer{
			CustomerName: "Valid Customer",
			AccountNo:    "1050001035901",
			Mobile:       "0911244913",
		}
	}
	
	// Add intentional errors as per requirements
	customers[50] = domain.Customer{
		CustomerName: "WRONG NAME FOR TESTING",
		AccountNo:    "1050001035901",
		Mobile:       "0919999999",
	}
	customers[51] = domain.Customer{
		CustomerName: "USMAN AHMED UMER",
		AccountNo:    "INVALID_ACCOUNT_NUMBER",
		Mobile:       "0987334171",
	}

	batches := domain.CreateBatchesFromCustomers(customers)

	// Should create 5 batches
	assert.Len(t, batches, 5)

	// Each batch should have 10 records except the last one
	for i := 0; i < 4; i++ {
		assert.Equal(t, 10, batches[i].TotalRecords)
		assert.Equal(t, i+1, batches[i].BatchNumber)
		assert.Equal(t, "pending", batches[i].Status)
	}

	// Last batch should have 12 records (50 + 2 intentional errors)
	assert.Equal(t, 12, batches[4].TotalRecords)
	assert.Equal(t, 5, batches[4].BatchNumber)
	assert.Equal(t, "pending", batches[4].Status)
}
