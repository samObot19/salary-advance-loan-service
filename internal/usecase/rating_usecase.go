package usecase

import (
    "context"
    "fmt"
    "time"
    "github.com/samObot19/salary-advance-loan-service/internal/domain"
    "github.com/samObot19/salary-advance-loan-service/internal/repository"
)

type RatingUsecase struct {
    ratingRepo     *repository.RatingRepository
    transactionRepo *repository.TransactionRepository
}

func NewRatingUsecase(ratingRepo *repository.RatingRepository, transactionRepo *repository.TransactionRepository) *RatingUsecase {
    return &RatingUsecase{ratingRepo: ratingRepo, transactionRepo: transactionRepo}
}

func (u *RatingUsecase) GenerateAndSaveRating(ctx context.Context, customerID string, initialBalance float64) (*domain.Rating, error) {
    txs, err := u.transactionRepo.GetByCustomerID(ctx, customerID)
    if err != nil {
        txs = generateSyntheticTransactions(initialBalance)
    }
    rating := domain.CalculateRating(txs, initialBalance)
    uuidVal, uuidErr := domain.ParseUUID(customerID)
    if uuidErr == nil {
        rating.CustomerID = uuidVal
    }
    if err := u.ratingRepo.Create(ctx, &rating); err != nil {
        return nil, err
    }
    return &rating, nil
}

// GenerateRatingBreakdown generates detailed rating breakdown without saving
func (u *RatingUsecase) GenerateRatingBreakdown(ctx context.Context, customerID string, initialBalance float64) (*domain.RatingBreakdown, error) {
    txs, err := u.transactionRepo.GetByCustomerID(ctx, customerID)
    if err != nil {
        txs = generateSyntheticTransactions(initialBalance)
    }
    
    breakdown := domain.CalculateRatingWithBreakdown(txs, initialBalance)
    uuidVal, uuidErr := domain.ParseUUID(customerID)
    if uuidErr == nil {
        breakdown.CustomerID = uuidVal
    }
    
    return &breakdown, nil
}

// generateSyntheticTransactions creates synthetic transactions for customers with no transactions
func generateSyntheticTransactions(initialBalance float64) []domain.Transaction {
    txs := []domain.Transaction{}
    balance := initialBalance
    
    // Generate 5 synthetic transactions over the past 6 months
    // This provides a realistic transaction pattern for rating calculation
    baseAmount := initialBalance * 0.1 // 10% of initial balance as base transaction amount
    
    for i := 0; i < 5; i++ {
        // Vary the transaction amount (±20% of base amount)
        variation := 0.8 + (float64(i%3) * 0.2) // 0.8, 1.0, 1.2
        amount := baseAmount * variation
        
        // Ensure we don't create negative balance
        if balance-amount < 0 {
            amount = balance * 0.9 // Use 90% of remaining balance
        }
        
        // Create transaction with realistic data
        tx := domain.Transaction{
            ExternalID:      fmt.Sprintf("SYNTH_%d", i+1),
            FromAccount:     "SYNTHETIC_ACCOUNT",
            ToAccount:       "CUSTOMER_ACCOUNT",
            Amount:          amount,
            Remark:          fmt.Sprintf("Synthetic transaction %d for rating calculation", i+1),
            TransactionType: "SYNTHETIC",
            RequestID:       fmt.Sprintf("REQ_SYNTH_%d", i+1),
            Reference:       fmt.Sprintf("REF_SYNTH_%d", i+1),
            TransactionDate: time.Now().AddDate(0, 0, -(i*30)), // Spread over 5 months
        }
        
        txs = append(txs, tx)
        balance -= amount
        
        // Stop if balance becomes too low
        if balance < initialBalance*0.1 {
            break
        }
    }
    
    return txs
}
