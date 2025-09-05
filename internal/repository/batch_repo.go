package repository

import (
	"context"
	"github.com/samObot19/salary-advance-loan-service/internal/domain"
	"gorm.io/gorm"
)

// BatchRepositoryInterface defines the interface for batch repository operations
type BatchRepositoryInterface interface {
	Create(ctx context.Context, batch *domain.Batch) error
	GetByID(ctx context.Context, id string) (*domain.Batch, error)
	GetAll(ctx context.Context) ([]domain.Batch, error)
	CreateValidationResult(ctx context.Context, result *domain.ValidationResult) error
	GetValidationResultsByBatchID(ctx context.Context, batchID string) ([]domain.ValidationResult, error)
}

type BatchRepository struct {
	db *gorm.DB
}

// Ensure BatchRepository implements BatchRepositoryInterface
var _ BatchRepositoryInterface = (*BatchRepository)(nil)

func NewBatchRepository(db *gorm.DB) *BatchRepository {
	return &BatchRepository{db: db}
}

func (r *BatchRepository) Create(ctx context.Context, batch *domain.Batch) error {
	return r.db.WithContext(ctx).Create(batch).Error
}

func (r *BatchRepository) GetByID(ctx context.Context, id string) (*domain.Batch, error) {
	var batch domain.Batch
	if err := r.db.WithContext(ctx).Preload("ValidationResults").First(&batch, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &batch, nil
}

func (r *BatchRepository) GetAll(ctx context.Context) ([]domain.Batch, error) {
	var batches []domain.Batch
	if err := r.db.WithContext(ctx).Preload("ValidationResults").Find(&batches).Error; err != nil {
		return nil, err
	}
	return batches, nil
}

func (r *BatchRepository) Update(ctx context.Context, batch *domain.Batch) error {
	return r.db.WithContext(ctx).Save(batch).Error
}

func (r *BatchRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&domain.Batch{}, "id = ?", id).Error
}

func (r *BatchRepository) CreateValidationResult(ctx context.Context, result *domain.ValidationResult) error {
	return r.db.WithContext(ctx).Create(result).Error
}

func (r *BatchRepository) GetValidationResultsByBatchID(ctx context.Context, batchID string) ([]domain.ValidationResult, error) {
	var results []domain.ValidationResult
	if err := r.db.WithContext(ctx).Where("batch_id = ?", batchID).Find(&results).Error; err != nil {
		return nil, err
	}
	return results, nil
}
