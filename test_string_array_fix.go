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
	fmt.Println("🧪 Testing StringArray fix for PostgreSQL text[] type...")

	// Initialize database
	database, err := db.NewPostgresDBFromEnv()
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Run migration to ensure schema is up to date
	if err := db.MigrateDB(); err != nil {
		log.Fatal("Failed to migrate database:", err)
	}

	fmt.Println("✅ Database migration completed")

	// Initialize repositories
	batchRepo := repository.NewBatchRepository(database)
	customerRepo := repository.NewCustomerRepository(database)
	transactionRepo := repository.NewTransactionRepository(database)

	// Initialize usecase
	batchUsecase := usecase.NewBatchUsecase(batchRepo, customerRepo, transactionRepo)

	// Create test data with errors
	canonicalCustomers := []domain.Customer{
		{
			CustomerName: "MEHADI ALIYE MOHAMMED",
			AccountNo:    "1050001035901",
			Mobile:       "0911244913",
		},
	}

	// Create sample customers with intentional errors
	sampleCustomers := []domain.Customer{
		{
			CustomerName: "MEHADI ALIYE MOHAMMED", // Valid
			AccountNo:    "1050001035901",
			Mobile:       "0911244913",
		},
		{
			CustomerName: "WRONG NAME FOR TESTING", // Invalid name
			AccountNo:    "1050001035901",
			Mobile:       "0919999999",
		},
		{
			CustomerName: "USMAN AHMED UMER", // Invalid account number
			AccountNo:    "INVALID_ACCOUNT_NUMBER",
			Mobile:       "0987334171",
		},
	}

	req := domain.BatchProcessingRequest{
		CanonicalCustomers: canonicalCustomers,
		SampleCustomers:    sampleCustomers,
		Transactions:       []domain.Transaction{},
	}

	// Test batch processing
	fmt.Println("🔄 Testing batch processing with StringArray...")
	response, err := batchUsecase.ProcessBatches(context.Background(), req, "testuser")
	if err != nil {
		log.Fatal("❌ Batch processing failed:", err)
	}

	fmt.Printf("✅ Batch processing completed successfully!\n")
	fmt.Printf("📊 Summary:\n")
	fmt.Printf("   - Total batches: %d\n", response.Summary.TotalBatches)
	fmt.Printf("   - Total records: %d\n", response.Summary.TotalRecords)
	fmt.Printf("   - Valid records: %d\n", response.Summary.ValidRecords)
	fmt.Printf("   - Invalid records: %d\n", response.Summary.InvalidRecords)
	fmt.Printf("   - Success rate: %.2f%%\n", response.Summary.SuccessRate)

	// Check validation results
	fmt.Printf("\n📋 Validation Results:\n")
	for i, result := range response.ValidationResults {
		fmt.Printf("   Record %d: Verified=%t, Errors=%v\n", i+1, result.Verified, []string(result.Errors))
	}

	// Test StringArray conversion
	fmt.Printf("\n🧪 Testing StringArray conversion:\n")
	testErrors := []string{"account number does not match format", "name does not match canonical list"}
	stringArray := domain.StringArray(testErrors)
	fmt.Printf("   Original: %v\n", testErrors)
	fmt.Printf("   StringArray: %v\n", stringArray)
	fmt.Printf("   Back to []string: %v\n", []string(stringArray))

	fmt.Println("\n🎉 StringArray fix test completed successfully!")
	fmt.Println("✅ The PostgreSQL text[] type issue has been resolved")
}
