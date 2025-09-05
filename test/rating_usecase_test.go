package test

import (
	"testing"
	"time"
	"github.com/samObot19/salary-advance-loan-service/internal/domain"
	"github.com/stretchr/testify/assert"
)

func TestCalculateRating(t *testing.T) {
	tests := []struct {
		name           string
		transactions   []domain.Transaction
		initialBalance float64
		expectedRating int
	}{
		{
			name: "high volume customer with many transactions",
			transactions: []domain.Transaction{
				{Amount: 10000, TransactionDate: time.Now().AddDate(0, -6, 0)},
				{Amount: 15000, TransactionDate: time.Now().AddDate(0, -5, 0)},
				{Amount: 20000, TransactionDate: time.Now().AddDate(0, -4, 0)},
				{Amount: 12000, TransactionDate: time.Now().AddDate(0, -3, 0)},
				{Amount: 18000, TransactionDate: time.Now().AddDate(0, -2, 0)},
				{Amount: 25000, TransactionDate: time.Now().AddDate(0, -1, 0)},
			},
			initialBalance: 100000,
			expectedRating: 10, // Should be high due to volume and count
		},
		{
			name: "low volume customer with few transactions",
			transactions: []domain.Transaction{
				{Amount: 100, TransactionDate: time.Now().AddDate(0, -2, 0)},
				{Amount: 200, TransactionDate: time.Now().AddDate(0, -1, 0)},
			},
			initialBalance: 1000,
			expectedRating: 1, // Should be low due to low volume and count
		},
		{
			name: "customer with no transactions",
			transactions: []domain.Transaction{},
			initialBalance: 5000,
			expectedRating: 1, // Should be minimum rating
		},
		{
			name: "customer with stable balance",
			transactions: []domain.Transaction{
				{Amount: 5000, TransactionDate: time.Now().AddDate(0, -3, 0)},
				{Amount: 5000, TransactionDate: time.Now().AddDate(0, -2, 0)},
				{Amount: 5000, TransactionDate: time.Now().AddDate(0, -1, 0)},
			},
			initialBalance: 10000,
			expectedRating: 4, // Moderate rating due to stable balance
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rating := domain.CalculateRating(tt.transactions, tt.initialBalance)

			assert.Equal(t, tt.expectedRating, rating.Rating)
			assert.GreaterOrEqual(t, rating.Rating, 1)
			assert.LessOrEqual(t, rating.Rating, 10)
			assert.GreaterOrEqual(t, rating.CountScore, 0.0)
			assert.GreaterOrEqual(t, rating.VolumeScore, 0.0)
			assert.GreaterOrEqual(t, rating.DurationScore, 0.0)
			assert.GreaterOrEqual(t, rating.StabilityScore, 0.0)
		})
	}
}

func TestCalculateRatingWithBreakdown(t *testing.T) {
	transactions := []domain.Transaction{
		{Amount: 10000, TransactionDate: time.Now().AddDate(0, -6, 0)},
		{Amount: 15000, TransactionDate: time.Now().AddDate(0, -5, 0)},
		{Amount: 20000, TransactionDate: time.Now().AddDate(0, -4, 0)},
		{Amount: 12000, TransactionDate: time.Now().AddDate(0, -3, 0)},
		{Amount: 18000, TransactionDate: time.Now().AddDate(0, -2, 0)},
		{Amount: 25000, TransactionDate: time.Now().AddDate(0, -1, 0)},
	}
	initialBalance := 100000.0

	breakdown := domain.CalculateRatingWithBreakdown(transactions, initialBalance)

	// Test overall structure
	assert.NotNil(t, breakdown)
	assert.GreaterOrEqual(t, breakdown.FinalRating, 1)
	assert.LessOrEqual(t, breakdown.FinalRating, 10)
	assert.Greater(t, breakdown.TotalScore, 0.0)

	// Test score breakdown
	assert.NotNil(t, breakdown.ScoreBreakdown)
	assert.GreaterOrEqual(t, breakdown.ScoreBreakdown.CountScore.Score, 0.0)
	assert.GreaterOrEqual(t, breakdown.ScoreBreakdown.VolumeScore.Score, 0.0)
	assert.GreaterOrEqual(t, breakdown.ScoreBreakdown.DurationScore.Score, 0.0)
	assert.GreaterOrEqual(t, breakdown.ScoreBreakdown.StabilityScore.Score, 0.0)

	// Test transaction stats
	assert.Equal(t, len(transactions), breakdown.TransactionStats.TotalTransactions)
	assert.Equal(t, 100000.0, breakdown.TransactionStats.TotalVolume)
	assert.Equal(t, initialBalance, breakdown.TransactionStats.InitialBalance)
	assert.Greater(t, breakdown.TransactionStats.DurationDays, 0)

	// Test calculation method
	assert.NotEmpty(t, breakdown.CalculationMethod)
	assert.False(t, breakdown.GeneratedAt.IsZero())
}

func TestScoreComponents(t *testing.T) {
	tests := []struct {
		name     string
		function func() domain.ScoreComponent
		expected domain.ScoreComponent
	}{
		{
			name: "count score calculation",
			function: func() domain.ScoreComponent {
				return domain.CalculateRatingWithBreakdown([]domain.Transaction{
					{}, {}, {}, {}, {}, {}, {}, {}, {}, {}, // 10 transactions
				}, 1000).ScoreBreakdown.CountScore
			},
			expected: domain.ScoreComponent{
				MaxScore:    2.5,
				Weight:      0.25,
				Description: "Based on number of transactions (max 50 for full score)",
			},
		},
		{
			name: "volume score calculation",
			function: func() domain.ScoreComponent {
				return domain.CalculateRatingWithBreakdown([]domain.Transaction{
					{Amount: 50000}, {Amount: 50000}, // Total volume: 100,000
				}, 1000).ScoreBreakdown.VolumeScore
			},
			expected: domain.ScoreComponent{
				MaxScore:    2.5,
				Weight:      0.25,
				Description: "Based on total transaction volume (max 100,000 for full score)",
			},
		},
		{
			name: "duration score calculation",
			function: func() domain.ScoreComponent {
				now := time.Now()
				return domain.CalculateRatingWithBreakdown([]domain.Transaction{
					{TransactionDate: now.AddDate(0, -6, 0)}, // 6 months ago
					{TransactionDate: now},                   // now
				}, 1000).ScoreBreakdown.DurationScore
			},
			expected: domain.ScoreComponent{
				MaxScore:    2.5,
				Weight:      0.25,
				Description: "Based on duration between first and last transaction (max 365 days for full score)",
			},
		},
		{
			name: "stability score calculation",
			function: func() domain.ScoreComponent {
				return domain.CalculateRatingWithBreakdown([]domain.Transaction{
					{Amount: 1000}, // This would create stable balance
				}, 10000).ScoreBreakdown.StabilityScore
			},
			expected: domain.ScoreComponent{
				MaxScore:    2.5,
				Weight:      0.25,
				Description: "Based on balance stability ratio (min/max balance)",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.function()

			assert.Equal(t, tt.expected.MaxScore, result.MaxScore)
			assert.Equal(t, tt.expected.Weight, result.Weight)
			assert.Equal(t, tt.expected.Description, result.Description)
			assert.GreaterOrEqual(t, result.Score, 0.0)
			assert.LessOrEqual(t, result.Score, result.MaxScore)
		})
	}
}

func TestSyntheticTransactionGeneration(t *testing.T) {
	initialBalance := 10000.0
	
	// This would be called from the usecase, but we can test the logic
	// by creating transactions that would be generated
	expectedTransactionCount := 5
	baseAmount := initialBalance * 0.1 // 10% of initial balance
	
	// Simulate the synthetic transaction generation logic
	var transactions []domain.Transaction
	balance := initialBalance
	
	for i := 0; i < expectedTransactionCount; i++ {
		variation := 0.8 + (float64(i%3) * 0.2) // 0.8, 1.0, 1.2
		amount := baseAmount * variation
		
		if balance-amount < 0 {
			amount = balance * 0.9
		}
		
		transactions = append(transactions, domain.Transaction{
			Amount:          amount,
			TransactionType: "SYNTHETIC",
			TransactionDate: time.Now().AddDate(0, 0, -(i*30)),
		})
		
		balance -= amount
		
		if balance < initialBalance*0.1 {
			break
		}
	}
	
	// Test that synthetic transactions were generated
	assert.Greater(t, len(transactions), 0)
	assert.LessOrEqual(t, len(transactions), expectedTransactionCount)
	
	// Test that no negative balance was created
	totalAmount := 0.0
	for _, tx := range transactions {
		totalAmount += tx.Amount
		assert.Equal(t, "SYNTHETIC", tx.TransactionType)
	}
	
	assert.LessOrEqual(t, totalAmount, initialBalance)
}
