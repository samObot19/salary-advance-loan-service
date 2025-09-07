// TransferFunds atomically transfers funds from one account to another
package usecase

import (
	"context"
	"github.com/samObot19/salary-advance-loan-service/internal/domain"
	"github.com/samObot19/salary-advance-loan-service/internal/repository"
	"github.com/google/uuid"
)

type TransactionUsecase struct {
	repo *repository.TransactionRepository
}

func NewTransactionUsecase(repo *repository.TransactionRepository) *TransactionUsecase {
	return &TransactionUsecase{repo: repo}
}

func (u *TransactionUsecase) CreateTransaction(ctx context.Context, tx *domain.Transaction) error {
	// Ensure externalId is set
	if tx.ExternalID == "" {
		tx.ExternalID = uuid.New().String()
	}
	return u.repo.Create(ctx, tx)
}

func (u *TransactionUsecase) GetTransactionByID(ctx context.Context, id string) (*domain.Transaction, error) {
	return u.repo.GetByID(ctx, id)
}

func (u *TransactionUsecase) GetAllTransactions(ctx context.Context) ([]domain.Transaction, error) {
	return u.repo.GetAll(ctx)
}

func (u *TransactionUsecase) UpdateTransaction(ctx context.Context, tx *domain.Transaction) error {
	return u.repo.Update(ctx, tx)
}

func (u *TransactionUsecase) DeleteTransaction(ctx context.Context, id string) error {
	return u.repo.Delete(ctx, id)
}


func (u *TransactionUsecase) TransferFunds(ctx context.Context, fromAccount, toAccount string, amount float64, remark, transactionType string) (*domain.Transaction, error) {
	return u.repo.TransferFunds(ctx, fromAccount, toAccount, amount, remark, transactionType)
}