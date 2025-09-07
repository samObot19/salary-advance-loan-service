package repository

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"github.com/samObot19/salary-advance-loan-service/internal/domain"
	"gorm.io/gorm"
)

// TransactionRepositoryInterface defines the interface for transaction repository operations
type TransactionRepositoryInterface interface {
	Create(ctx context.Context, transaction *domain.Transaction) error
	GetByID(ctx context.Context, id string) (*domain.Transaction, error)
	GetAll(ctx context.Context) ([]domain.Transaction, error)
	GetByCustomerID(ctx context.Context, customerID string) ([]domain.Transaction, error)
	Update(ctx context.Context, transaction *domain.Transaction) error
	Delete(ctx context.Context, id string) error
	TransferFunds(ctx context.Context, fromAccount, toAccount string, amount float64, remark, transactionType string) (*domain.Transaction, error)
}

type TransactionRepository struct {
	db *gorm.DB
}

// DB exposes the underlying *gorm.DB instance
func (r *TransactionRepository) DB() *gorm.DB {
	return r.db
}

// Ensure TransactionRepository implements TransactionRepositoryInterface
var _ TransactionRepositoryInterface = (*TransactionRepository)(nil)

func NewTransactionRepository(db *gorm.DB) *TransactionRepository {
	return &TransactionRepository{db: db}
}

func (r *TransactionRepository) GetByCustomerID(ctx context.Context, customerID string) ([]domain.Transaction, error) {
	var txs []domain.Transaction
	if err := r.db.WithContext(ctx).Where("from_account = ? OR to_account = ?", customerID, customerID).Find(&txs).Error; err != nil {
		return nil, err
	}
	return txs, nil
}
func (r *TransactionRepository) Create(ctx context.Context, tx *domain.Transaction) error {
	return r.db.WithContext(ctx).Create(tx).Error
}

func (r *TransactionRepository) GetByID(ctx context.Context, id string) (*domain.Transaction, error) {
	var tx domain.Transaction
	if err := r.db.WithContext(ctx).First(&tx, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &tx, nil
}

func (r *TransactionRepository) GetAll(ctx context.Context) ([]domain.Transaction, error) {
	var txs []domain.Transaction
	if err := r.db.WithContext(ctx).Find(&txs).Error; err != nil {
		return nil, err
	}
	return txs, nil
}

func (r *TransactionRepository) Update(ctx context.Context, tx *domain.Transaction) error {
	return r.db.WithContext(ctx).Save(tx).Error
}

func (r *TransactionRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&domain.Transaction{}, "id = ?", id).Error
}

// TransferFunds atomically transfers funds and returns the created transaction
func (r *TransactionRepository) TransferFunds(ctx context.Context, fromAccount, toAccount string, amount float64, remark, transactionType string) (*domain.Transaction, error) {
	var createdTx domain.Transaction
	err := r.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var fromCustomer, toCustomer domain.Customer
		if err := tx.Where("account_no = ?", fromAccount).First(&fromCustomer).Error; err != nil {
			return err
		}
		if err := tx.Where("account_no = ?", toAccount).First(&toCustomer).Error; err != nil {
			return err
		}
		// Check sufficient balance
		if fromCustomer.CustomerBalance < amount {
			return errors.New("insufficient funds")
		}
		// Update balances
		fromCustomer.CustomerBalance -= amount
		toCustomer.CustomerBalance += amount
		if err := tx.Save(&fromCustomer).Error; err != nil {
			return err
		}
		if err := tx.Save(&toCustomer).Error; err != nil {
			return err
		}
		// Create transaction record
		transaction := domain.Transaction{
			ID:                  uuid.New(),
			ExternalID:          uuid.New().String(),
			FromAccount:         fromAccount,
			ToAccount:           toAccount,
			Amount:              amount,
			Remark:              remark,
			TransactionType:     transactionType,
			RequestID:           "REQ123456",
			Reference:           "REF987654",
			ThirdPartyReference: ptrString("TPR-001"),
			InstitutionID:       ptrString("INST-001"),
			ClearedBalance:      ptrFloat64(1000.00),
			TransactionDate:     tx.NowFunc(),
			BillerID:            ptrString("BILLER-001"),
			CustomerAccountNo:   fromAccount,
		}
		if err := tx.Create(&transaction).Error; err != nil {
			return err
		}
		createdTx = transaction
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &createdTx, nil
}

// Helper functions for pointer fields
func ptrString(s string) *string { return &s }
func ptrFloat64(f float64) *float64 { return &f }