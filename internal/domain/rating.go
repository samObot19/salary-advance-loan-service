package domain

import (
	"time"
	"github.com/google/uuid"
)

type Rating struct {
	ID             uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	CustomerID     uuid.UUID `gorm:"type:uuid;unique;not null" json:"customerId"`
	Rating         int       `gorm:"check:rating >= 1 AND rating <= 10" json:"rating"`
	CountScore     float64   `gorm:"type:numeric(5,2)" json:"countScore"`
	VolumeScore    float64   `gorm:"type:numeric(5,2)" json:"volumeScore"`
	DurationScore  float64   `gorm:"type:numeric(5,2)" json:"durationScore"`
	StabilityScore float64   `gorm:"type:numeric(5,2)" json:"stabilityScore"`
	TotalScore     float64   `gorm:"type:numeric(5,2)" json:"totalScore"`
	CreatedAt      time.Time `gorm:"autoCreateTime" json:"createdAt"`
}

// RatingBreakdown provides detailed breakdown of rating calculation
type RatingBreakdown struct {
	CustomerID        uuid.UUID `json:"customerId"`
	FinalRating       int       `json:"finalRating"`
	TotalScore        float64   `json:"totalScore"`
	ScoreBreakdown    ScoreBreakdown `json:"scoreBreakdown"`
	TransactionStats  TransactionStats `json:"transactionStats"`
	CalculationMethod string    `json:"calculationMethod"`
	GeneratedAt       time.Time `json:"generatedAt"`
}

// ScoreBreakdown shows how each component contributes to the final score
type ScoreBreakdown struct {
	CountScore     ScoreComponent `json:"countScore"`
	VolumeScore    ScoreComponent `json:"volumeScore"`
	DurationScore  ScoreComponent `json:"durationScore"`
	StabilityScore ScoreComponent `json:"stabilityScore"`
}

// ScoreComponent represents a single scoring component
type ScoreComponent struct {
	RawValue    float64 `json:"rawValue"`
	Score       float64 `json:"score"`
	MaxScore    float64 `json:"maxScore"`
	Weight      float64 `json:"weight"`
	Description string  `json:"description"`
}

// TransactionStats provides statistics about the customer's transactions
type TransactionStats struct {
	TotalTransactions int     `json:"totalTransactions"`
	TotalVolume       float64 `json:"totalVolume"`
	AverageAmount     float64 `json:"averageAmount"`
	DurationDays      int     `json:"durationDays"`
	MinBalance        float64 `json:"minBalance"`
	MaxBalance        float64 `json:"maxBalance"`
	InitialBalance    float64 `json:"initialBalance"`
	HasSyntheticData  bool    `json:"hasSyntheticData"`
}

func CalculateRating(transactions []Transaction, initialBalance float64) Rating {
	breakdown := CalculateRatingWithBreakdown(transactions, initialBalance)
	
	return Rating{
		Rating:         breakdown.FinalRating,
		CountScore:     breakdown.ScoreBreakdown.CountScore.Score,
		VolumeScore:    breakdown.ScoreBreakdown.VolumeScore.Score,
		DurationScore:  breakdown.ScoreBreakdown.DurationScore.Score,
		StabilityScore: breakdown.ScoreBreakdown.StabilityScore.Score,
		TotalScore:     breakdown.TotalScore,
		CreatedAt:      time.Now(),
	}
}

// CalculateRatingWithBreakdown provides detailed breakdown of rating calculation
func CalculateRatingWithBreakdown(transactions []Transaction, initialBalance float64) RatingBreakdown {
	n := float64(len(transactions))
	totalVolume := 0.0
	minBalance := initialBalance
	maxBalance := initialBalance
	balances := []float64{initialBalance}
	var firstTime, lastTime time.Time
	hasSyntheticData := false
	
	// Check if any transactions are synthetic
	for _, tx := range transactions {
		if tx.TransactionType == "SYNTHETIC" {
			hasSyntheticData = true
			break
		}
	}
	
	for i, tx := range transactions {
		totalVolume += tx.Amount
		t := tx.TransactionDate
		if i == 0 {
			firstTime = t
		}
		lastTime = t
		prev := balances[len(balances)-1]
		next := prev + tx.Amount
		balances = append(balances, next)
		if next < minBalance {
			minBalance = next
		}
		if next > maxBalance {
			maxBalance = next
		}
	}
	
	// Calculate duration in days
	durationDays := 0
	if !firstTime.IsZero() && !lastTime.IsZero() {
		durationDays = int(lastTime.Sub(firstTime).Hours() / 24.0)
	}
	
	// Calculate scores with detailed breakdown
	countScore := calculateCountScore(n)
	volumeScore := calculateVolumeScore(totalVolume)
	durationScore := calculateDurationScore(durationDays)
	stabilityScore := calculateStabilityScore(minBalance, maxBalance)
	
	totalScore := countScore.Score + volumeScore.Score + durationScore.Score + stabilityScore.Score
	
	// Normalize to 1-10 scale
	finalRating := int(totalScore)
	if finalRating > 10 {
		finalRating = 10
	}
	if finalRating < 1 {
		finalRating = 1
	}
	
	return RatingBreakdown{
		CustomerID:   uuid.New(), // This should be set by the caller
		FinalRating:  finalRating,
		TotalScore:   totalScore,
		ScoreBreakdown: ScoreBreakdown{
			CountScore:     countScore,
			VolumeScore:    volumeScore,
			DurationScore:  durationScore,
			StabilityScore: stabilityScore,
		},
		TransactionStats: TransactionStats{
			TotalTransactions: len(transactions),
			TotalVolume:       totalVolume,
			AverageAmount:     totalVolume / n,
			DurationDays:      durationDays,
			MinBalance:        minBalance,
			MaxBalance:        maxBalance,
			InitialBalance:    initialBalance,
			HasSyntheticData:  hasSyntheticData,
		},
		CalculationMethod: "Weighted sum of transaction count, volume, duration, and balance stability",
		GeneratedAt:       time.Now(),
	}
}

// Individual score calculation functions
func calculateCountScore(transactionCount float64) ScoreComponent {
	maxCount := 50.0 // Maximum expected transactions for scoring
	rawValue := transactionCount
	score := (transactionCount / maxCount) * 2.5
	if score > 2.5 {
		score = 2.5
	}
	
	return ScoreComponent{
		RawValue:    rawValue,
		Score:       score,
		MaxScore:    2.5,
		Weight:      0.25,
		Description: "Based on number of transactions (max 50 for full score)",
	}
}

func calculateVolumeScore(totalVolume float64) ScoreComponent {
	maxVolume := 100000.0 // Maximum expected volume for scoring
	rawValue := totalVolume
	score := (totalVolume / maxVolume) * 2.5
	if score > 2.5 {
		score = 2.5
	}
	
	return ScoreComponent{
		RawValue:    rawValue,
		Score:       score,
		MaxScore:    2.5,
		Weight:      0.25,
		Description: "Based on total transaction volume (max 100,000 for full score)",
	}
}

func calculateDurationScore(durationDays int) ScoreComponent {
	maxDuration := 365 // Maximum expected duration for scoring
	rawValue := float64(durationDays)
	score := (rawValue / float64(maxDuration)) * 2.5
	if score > 2.5 {
		score = 2.5
	}
	
	return ScoreComponent{
		RawValue:    rawValue,
		Score:       score,
		MaxScore:    2.5,
		Weight:      0.25,
		Description: "Based on duration between first and last transaction (max 365 days for full score)",
	}
}

func calculateStabilityScore(minBalance, maxBalance float64) ScoreComponent {
	rawValue := minBalance
	score := 0.0
	if maxBalance > 0 {
		stabilityRatio := minBalance / maxBalance
		score = stabilityRatio * 2.5
	}
	
	return ScoreComponent{
		RawValue:    rawValue,
		Score:       score,
		MaxScore:    2.5,
		Weight:      0.25,
		Description: "Based on balance stability ratio (min/max balance)",
	}
}
