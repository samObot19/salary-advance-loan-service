package test

import (
	"context"
	"testing"
	"time"
	"github.com/samObot19/salary-advance-loan-service/internal/domain"
	"github.com/samObot19/salary-advance-loan-service/internal/usecase"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockBatchRepository is a mock implementation of BatchRepositoryInterface
type MockBatchRepository struct {
	mock.Mock
}

// Ensure MockBatchRepository implements BatchRepositoryInterface
var _ repository.BatchRepositoryInterface = (*MockBatchRepository)(nil)

func (m *MockBatchRepository) Create(ctx context.Context, batch *domain.Batch) error {
	args := m.Called(ctx, batch)
	return args.Error(0)
}

func (m *MockBatchRepository) GetByID(ctx context.Context, id string) (*domain.Batch, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Batch), args.Error(1)
}

func (m *MockBatchRepository) GetAll(ctx context.Context) ([]domain.Batch, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]domain.Batch), args.Error(1)
}

func (m *MockBatchRepository) Update(ctx context.Context, batch *domain.Batch) error {
	args := m.Called(ctx, batch)
	return args.Error(0)
}

func (m *MockBatchRepository) Delete(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockBatchRepository) CreateValidationResult(ctx context.Context, result *domain.ValidationResult) error {
	args := m.Called(ctx, result)
	return args.Error(0)
}

func (m *MockBatchRepository) GetValidationResultsByBatchID(ctx context.Context, batchID string) ([]domain.ValidationResult, error) {
	args := m.Called(ctx, batchID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]domain.ValidationResult), args.Error(1)
}

// MockCustomerRepository is a mock implementation of CustomerRepositoryInterface
type MockCustomerRepository struct {
	mock.Mock
}

// Ensure MockCustomerRepository implements CustomerRepositoryInterface
var _ repository.CustomerRepositoryInterface = (*MockCustomerRepository)(nil)

func (m *MockCustomerRepository) Create(ctx context.Context, customer *domain.Customer) error {
	args := m.Called(ctx, customer)
	return args.Error(0)
}

func (m *MockCustomerRepository) GetByID(ctx context.Context, id string) (*domain.Customer, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Customer), args.Error(1)
}

func (m *MockCustomerRepository) GetAll(ctx context.Context) ([]domain.Customer, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]domain.Customer), args.Error(1)
}

func (m *MockCustomerRepository) Update(ctx context.Context, customer *domain.Customer) error {
	args := m.Called(ctx, customer)
	return args.Error(0)
}

func (m *MockCustomerRepository) Delete(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// MockTransactionRepository is a mock implementation of TransactionRepositoryInterface
type MockTransactionRepository struct {
	mock.Mock
}

// Ensure MockTransactionRepository implements TransactionRepositoryInterface
var _ repository.TransactionRepositoryInterface = (*MockTransactionRepository)(nil)

func (m *MockTransactionRepository) Create(ctx context.Context, tx *domain.Transaction) error {
	args := m.Called(ctx, tx)
	return args.Error(0)
}

func (m *MockTransactionRepository) GetByID(ctx context.Context, id string) (*domain.Transaction, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Transaction), args.Error(1)
}

func (m *MockTransactionRepository) GetAll(ctx context.Context) ([]domain.Transaction, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]domain.Transaction), args.Error(1)
}

func (m *MockTransactionRepository) Update(ctx context.Context, tx *domain.Transaction) error {
	args := m.Called(ctx, tx)
	return args.Error(0)
}

func (m *MockTransactionRepository) Delete(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockTransactionRepository) GetByCustomerID(ctx context.Context, customerID string) ([]domain.Transaction, error) {
	args := m.Called(ctx, customerID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]domain.Transaction), args.Error(1)
}

func TestBatchProcessing(t *testing.T) {
	mockBatchRepo := new(MockBatchRepository)
	mockCustomerRepo := new(MockCustomerRepository)
	mockTransactionRepo := new(MockTransactionRepository)
	
	batchUsecase := usecase.NewBatchUsecase(mockBatchRepo, mockCustomerRepo, mockTransactionRepo)

	// Create test data
	canonicalCustomers := []domain.Customer{
		{
			CustomerName: "MEHADI ALIYE MOHAMMED",
			AccountNo:    "1050001035901",
			Mobile:       "0911244913",
		},
		{
			CustomerName: "USMAN AHMED UMER",
			AccountNo:    "1050001032701",
			Mobile:       "0987334171",
		},
	}

	sampleCustomers := []domain.Customer{
		{
			CustomerName: "MEHADI ALIYE MOHAMMED",
			AccountNo:    "1050001035901",
			Mobile:       "0911244913",
		},
		{
			CustomerName: "WRONG NAME FOR TESTING",
			AccountNo:    "1050001032701",
			Mobile:       "0987334171",
		},
	}

	transactions := []domain.Transaction{
		{
			ExternalID:      "TXN001",
			FromAccount:     "1050001035901",
			Amount:          5000.0,
			TransactionDate: time.Now(),
		},
	}

	req := domain.BatchProcessingRequest{
		CanonicalCustomers: canonicalCustomers,
		SampleCustomers:    sampleCustomers,
		Transactions:       transactions,
	}

	// Setup mocks
	mockBatchRepo.On("Create", mock.Anything, mock.AnythingOfType("*domain.Batch")).Return(nil)
	mockBatchRepo.On("CreateValidationResult", mock.Anything, mock.AnythingOfType("*domain.ValidationResult")).Return(nil)
	mockCustomerRepo.On("Create", mock.Anything, mock.AnythingOfType("*domain.Customer")).Return(nil)
	mockTransactionRepo.On("Create", mock.Anything, mock.AnythingOfType("*domain.Transaction")).Return(nil)

	// Test batch processing
	response, err := batchUsecase.ProcessBatches(context.Background(), req, "testuser")

	assert.NoError(t, err)
	assert.NotNil(t, response)
	assert.Len(t, response.Batches, 1) // Only 2 customers, so 1 batch
	assert.Len(t, response.ValidationResults, 2)
	assert.Equal(t, 1, response.Summary.ValidRecords)
	assert.Equal(t, 1, response.Summary.InvalidRecords)
	assert.Equal(t, 2, response.Summary.TotalRecords)

	mockBatchRepo.AssertExpectations(t)
	mockCustomerRepo.AssertExpectations(t)
	mockTransactionRepo.AssertExpectations(t)
}

func TestBatchProcessingWithFiveBatches(t *testing.T) {
	// Create 52 customers (50 valid + 2 with intentional errors)
	sampleCustomers := make([]domain.Customer, 52)
	for i := 0; i < 50; i++ {
		sampleCustomers[i] = domain.Customer{
			CustomerName: "MEHADI ALIYE MOHAMMED",
			AccountNo:    "1050001035901",
			Mobile:       "0911244913",
		}
	}
	
	// Add intentional errors as per requirements
	sampleCustomers[50] = domain.Customer{
		CustomerName: "WRONG NAME FOR TESTING",
		AccountNo:    "1050001035901",
		Mobile:       "0919999999",
	}
	sampleCustomers[51] = domain.Customer{
		CustomerName: "USMAN AHMED UMER",
		AccountNo:    "INVALID_ACCOUNT_NUMBER",
		Mobile:       "0987334171",
	}

	canonicalCustomers := []domain.Customer{
		{
			CustomerName: "MEHADI ALIYE MOHAMMED",
			AccountNo:    "1050001035901",
			Mobile:       "0911244913",
		},
	}

	req := domain.BatchProcessingRequest{
		CanonicalCustomers: canonicalCustomers,
		SampleCustomers:    sampleCustomers,
		Transactions:       []domain.Transaction{},
	}

	mockBatchRepo := new(MockBatchRepository)
	mockCustomerRepo := new(MockCustomerRepository)
	mockTransactionRepo := new(MockTransactionRepository)
	
	batchUsecase := usecase.NewBatchUsecase(mockBatchRepo, mockCustomerRepo, mockTransactionRepo)

	// Setup mocks
	mockBatchRepo.On("Create", mock.Anything, mock.AnythingOfType("*domain.Batch")).Return(nil)
	mockBatchRepo.On("CreateValidationResult", mock.Anything, mock.AnythingOfType("*domain.ValidationResult")).Return(nil)
	mockCustomerRepo.On("Create", mock.Anything, mock.AnythingOfType("*domain.Customer")).Return(nil)

	response, err := batchUsecase.ProcessBatches(context.Background(), req, "testuser")

	assert.NoError(t, err)
	assert.NotNil(t, response)
	assert.Len(t, response.Batches, 5) // Should create 5 batches
	assert.Equal(t, 50, response.Summary.ValidRecords) // 50 valid customers
	assert.Equal(t, 2, response.Summary.InvalidRecords) // 2 invalid customers
	assert.Equal(t, 52, response.Summary.TotalRecords) // Total 52 customers

	// Check that batches 4 and 5 have the intentional errors
	assert.Equal(t, 10, response.Batches[3].TotalRecords) // Batch 4: 10 records
	assert.Equal(t, 12, response.Batches[4].TotalRecords) // Batch 5: 12 records (10 + 2 errors)

	mockBatchRepo.AssertExpectations(t)
	mockCustomerRepo.AssertExpectations(t)
	mockTransactionRepo.AssertExpectations(t)
}
