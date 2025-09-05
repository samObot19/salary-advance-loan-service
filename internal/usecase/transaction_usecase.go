package usecase

import (
	"context"
	"github.com/samObot19/salary-advance-loan-service/internal/domain"
	"github.com/samObot19/salary-advance-loan-service/internal/repository"
)

type TransactionUsecase struct {
	repo *repository.TransactionRepository
}

func NewTransactionUsecase(repo *repository.TransactionRepository) *TransactionUsecase {
	return &TransactionUsecase{repo: repo}
}

func (u *TransactionUsecase) CreateTransaction(ctx context.Context, tx *domain.Transaction) error {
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
