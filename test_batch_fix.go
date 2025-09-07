package main

import (
	"context"
	"fmt"
	"log"
	"os"
	
	"github.com/samObot19/salary-advance-loan-service/internal/infrastructure/db"
	"github.com/samObot19/salary-advance-loan-service/internal/domain"
	"github.com/samObot19/salary-advance-loan-service/internal/repository"
	"github.com/samObot19/salary-advance-loan-service/internal/usecase"
)

func main() {
	// Load environment variables
	if err := os.Setenv("DATABASE_URL", "postgres://postgres:password@localhost:5432/salary_advance_db?sslmode=disable"); err != nil {
		log.Fatal("Failed to set DATABASE_URL:", err)
	}

	// Initialize database
	database, err := db.NewPostgresDBFromEnv()
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Run migration
	if err := db.MigrateDB(); err != nil {
		log.Fatal("Failed to migrate database:", err)
	}

	fmt.Println("Database migration completed successfully!")

	// Initialize repositories
	batchRepo := repository.NewBatchRepository(database)
	customerRepo := repository.NewCustomerRepository(database)
	transactionRepo := repository.NewTransactionRepository(database)

	// Initialize usecase
	batchUsecase := usecase.NewBatchUsecase(batchRepo, customerRepo, transactionRepo)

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

	// Create 52 sample customers (50 valid + 2 with intentional errors)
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

	req := domain.BatchProcessingRequest{
		CanonicalCustomers: canonicalCustomers,
		SampleCustomers:    sampleCustomers,
		Transactions:       []domain.Transaction{},
	}

	// Test batch processing
	fmt.Println("Testing batch processing...")
	response, err := batchUsecase.ProcessBatches(context.Background(), req, "testuser")
	if err != nil {
		log.Fatal("Batch processing failed:", err)
	}

	fmt.Printf("✅ Batch processing completed successfully!\n")
	fmt.Printf("📊 Summary:\n")
	fmt.Printf("   - Total batches: %d\n", response.Summary.TotalBatches)
	fmt.Printf("   - Total records: %d\n", response.Summary.TotalRecords)
	fmt.Printf("   - Valid records: %d\n", response.Summary.ValidRecords)
	fmt.Printf("   - Invalid records: %d\n", response.Summary.InvalidRecords)
	fmt.Printf("   - Success rate: %.2f%%\n", response.Summary.SuccessRate)
	fmt.Printf("   - Processing time: %v\n", response.Summary.ProcessingTime)

	// Verify batches were created
	batches, err := batchUsecase.GetAllBatches(context.Background())
	if err != nil {
		log.Fatal("Failed to get batches:", err)
	}

	fmt.Printf("\n📋 Batch Details:\n")
	for _, batch := range batches {
		fmt.Printf("   - Batch %d: %d total, %d valid, %d invalid\n", 
			batch.BatchNumber, batch.TotalRecords, batch.ValidRecords, batch.InvalidRecords)
	}

	fmt.Println("\n🎉 Test completed successfully! The foreign key constraint issue has been fixed.")
}
