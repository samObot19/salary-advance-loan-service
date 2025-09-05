package main

import (
    "encoding/json"
    //"io/ioutil"
    "log"
    "os"
    "github.com/sirupsen/logrus"
    "github.com/samObot19/salary-advance-loan-service/internal/delivery/http"
    "github.com/samObot19/salary-advance-loan-service/internal/delivery/router"
    "github.com/samObot19/salary-advance-loan-service/internal/infrastructure/logger"
    "github.com/samObot19/salary-advance-loan-service/internal/infrastructure/db"
    "github.com/samObot19/salary-advance-loan-service/internal/repository"
    "github.com/samObot19/salary-advance-loan-service/internal/usecase"
    "github.com/samObot19/salary-advance-loan-service/internal/domain"
)

func main() {
    // Initialize logger with configuration
    logger.InitLoggerWithConfig(&logger.LogConfig{
        Level:      logger.InfoLevel,
        Format:     "json",
        Output:     "stdout",
        FilePath:   "logs/app.log",
        MaxSize:    100,
        MaxBackups: 5,
        MaxAge:     30,
        Compress:   true,
        Caller:     true,
        Pretty:     false,
    })
    logger.Log.Info("Starting Salary Advance Loan Service")

    // Initialize DB
    database, err := db.NewPostgresDBFromEnv()
    if err != nil {
        logger.LogError(err, "Failed to connect to database", logrus.Fields{
            "component": "database",
            "action":    "connection",
        })
        log.Fatalf("Failed to connect to database: %v", err)
    }

    // Initialize repositories
    customerRepo := repository.NewCustomerRepository(database)
    transactionRepo := repository.NewTransactionRepository(database)
    ratingRepo := repository.NewRatingRepository(database)
    userRepo := repository.NewUserRepository(database)
    batchRepo := repository.NewBatchRepository(database)

    // Load canonical customers from customers.json
    canonicalList := make(map[string]domain.Customer)
    canonicalFile := "customers.json" 
    file, err := os.Open(canonicalFile)
    if err != nil {
        log.Fatalf("Failed to open canonical list: %v", err)
    }
    defer file.Close()
    var customers []struct {
        CustomerName    string  `json:"customerName"`
        Mobile          string  `json:"mobile"`
        AccountNo       string  `json:"accountNo"`
        BranchName      string  `json:"branchName"`
        ProductName     string  `json:"productName"`
        CustomerId      string  `json:"customerId"`
        BranchCode      string  `json:"branchCode"`
        CustomerBalance float64 `json:"customerBalance"`
    }
    decoder := json.NewDecoder(file)
    if err := decoder.Decode(&customers); err != nil {
        log.Fatalf("Failed to decode canonical list: %v", err)
    }
    for _, c := range customers {
        canonicalList[c.AccountNo] = domain.Customer{
            CustomerName:    c.CustomerName,
            Mobile:          c.Mobile,
            AccountNo:       c.AccountNo,
            BranchName:      c.BranchName,
            ProductName:     c.ProductName,
            CustomerID:      c.CustomerId,
            BranchCode:      c.BranchCode,
            CustomerBalance: c.CustomerBalance,
        }
    }
    log.Printf("Loaded %d canonical customers", len(canonicalList))

    // Initialize usecases
    customerUsecase := usecase.NewCustomerUsecase(customerRepo, canonicalList)
    transactionUsecase := usecase.NewTransactionUsecase(transactionRepo)
    ratingUsecase := usecase.NewRatingUsecase(ratingRepo, transactionRepo)
    authUsecase := usecase.NewAuthUsecase(userRepo)
    batchUsecase := usecase.NewBatchUsecase(batchRepo, customerRepo, transactionRepo)

    // Initialize handlers
    customerHandler := http.NewCustomerHandler(customerUsecase)
    transactionHandler := http.NewTransactionHandler(transactionUsecase)
    ratingHandler := http.NewRatingHandler(ratingUsecase)
    authHandler := http.NewAuthHandler(authUsecase)
    validationHandler := http.NewValidationHandler(customerUsecase)
    batchHandler := http.NewBatchHandler(batchUsecase)

    r := router.SetupRouter(
        customerHandler,
        transactionHandler,
        ratingHandler,
        authHandler,
        validationHandler,
        batchHandler,
    )

    port := os.Getenv("PORT")
    if port == "" {
        port = "8080"
    }
    log.Printf("Starting server on port %s", port)
    if err := r.Run(":" + port); err != nil {
        log.Fatalf("Server failed: %v", err)
    }
}
