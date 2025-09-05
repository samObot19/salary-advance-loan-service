package repository

import (
    "context"
    "github.com/samObot19/salary-advance-loan-service/internal/domain"
    "gorm.io/gorm"
)

type RatingRepository struct {
    db *gorm.DB
}

func NewRatingRepository(db *gorm.DB) *RatingRepository {
    return &RatingRepository{db: db}
}

func (r *RatingRepository) Create(ctx context.Context, rating *domain.Rating) error {
    return r.db.WithContext(ctx).Create(rating).Error
}

func (r *RatingRepository) GetByCustomerID(ctx context.Context, customerID string) (*domain.Rating, error) {
    var rating domain.Rating
    if err := r.db.WithContext(ctx).First(&rating, "customer_id = ?", customerID).Error; err != nil {
        return nil, err
    }
    return &rating, nil
}
