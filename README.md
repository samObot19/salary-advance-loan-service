# 📚 API Documentation

For detailed API endpoints, request/response examples, and usage instructions, see the official Postman documentation:

[Salary Advance Loan Service API (Postman)](https://documenter.getpostman.com/view/31283115/2sB3HkrLy1)

# Salary Advance Loan Service

A comprehensive backend service built in Go for managing salary advance loan operations with secure authentication, data validation, and customer transaction rating.

## 🚀 Features

- **JWT-based Authentication & Authorization** with role-based access control
- **Secure Password Storage** using bcrypt hashing
- **Rate Limiting** for login attempts to prevent brute force attacks
- **Data Validation** against canonical customer lists
- **Batch Processing** of customer records with error detection
- **Transaction Rating System** with detailed breakdown
- **Synthetic Transaction Generation** for customers without transaction history
- **Comprehensive Logging** with structured logging, context awareness, and performance metrics
- **Docker Support** for easy deployment

## 🏗️ Architecture

This service follows **Clean Architecture** principles with clear separation of concerns:

```
├── cmd/                    # Application entry points
├── internal/
│   ├── domain/            # Business entities and logic
│   ├── repository/        # Data access layer
│   ├── usecase/           # Business logic layer
│   ├── delivery/          # HTTP handlers and middleware
│   └── infrastructure/     # External dependencies (DB, logging, etc.)
├── test/                  # Unit tests
└── config/                # Configuration and migrations
```

## 📋 Requirements Met

### ✅ Authentication & Authorization
- JWT-based authentication with secure token generation
- Two roles: `admin` and `uploader`
- Password hashing using bcrypt
- Rate limiting for login attempts (5 attempts per minute)
- Role-based endpoint protection

### ✅ Data Validation
- Reads three files: `customers.json`, `sample_customers.csv`, `transactions.json`
- Supports CSV format for sample customer data
- Validates customer records against canonical list
- Detects intentional errors:
  - Invalid account number format (must be 13 digits)
  - Name mismatches (case-insensitive comparison)
- Generates detailed validation reports

### ✅ Batch Processing
- Splits 52 customer records into 5 batches (3 valid + 2 with errors)
- Each batch contains 10 records (except last batch with 12)
- Intentional errors in batches 4 and 5:
  - Batch 4: One record with invalid name
  - Batch 5: One record with invalid account number
- All records saved with validation status

### ✅ Transaction Generation & Rating
- Maps transactions to customers from `transactions.json`
- Generates synthetic transactions for customers without transaction history
- Calculates customer rating (1-10) based on:
  - **Transaction Count**: Number of transactions (max 50 for full score)
  - **Transaction Volume**: Total transaction amount (max 100,000 for full score)
  - **Duration**: Time between first and last transaction (max 365 days for full score)
  - **Balance Stability**: Ratio of minimum to maximum balance
- Provides detailed rating breakdown with component scores

## 🔧 Installation & Setup

### Prerequisites
- Go 1.23+
- PostgreSQL 12+
- Docker (optional)

### Environment Variables
Create a `.env` file:
```bash
DATABASE_URL=postgres://username:password@localhost:5432/salary_advance_db?sslmode=disable
PORT=8080
JWT_SECRET=your-secret-key-here
```

### Database Setup
```bash
# Run migrations
go run config/migrate/main.go
```

### Running the Service
```bash
# Development
go run cmd/server/main.go

# With Docker
docker build -t salary-advance-service .
docker run -p 8080:8080 --env-file .env salary-advance-service
```

## 📚 API Endpoints

### Authentication (Public)
- `POST /signup` - Create new user account
- `POST /login` - Authenticate user and get JWT token

### Admin Endpoints (Requires `admin` role)
- `POST /api/admin/batches/process` - Process customer batches from JSON files
- `GET /api/admin/batches/` - Get all processed batches
- `GET /api/admin/batches/:id` - Get specific batch details
- `GET /api/admin/batches/:id/validation-results` - Get validation results for batch

### Uploader Endpoints (Requires `uploader` or `admin` role)
- `POST /api/uploader/customers/` - Create customer
- `GET /api/uploader/customers/` - Get all customers
- `GET /api/uploader/customers/:id` - Get customer by ID
- `PUT /api/uploader/customers/:id` - Update customer
- `DELETE /api/uploader/customers/:id` - Delete customer
- `POST /api/uploader/transactions/` - Create transaction
- `GET /api/uploader/transactions/` - Get all transactions
- `GET /api/uploader/ratings/:customerId` - Get customer rating
- `GET /api/uploader/ratings/:customerId/breakdown` - Get detailed rating breakdown
- `POST /api/uploader/validate/customer` - Validate single customer

## 🔐 Security Measures

### Authentication
- **JWT Tokens**: Secure token-based authentication with 24-hour expiration
- **Password Hashing**: bcrypt with default cost for secure password storage
- **Role-Based Access**: Granular permissions based on user roles

### Rate Limiting
- **Login Protection**: 5 login attempts per minute per IP address
- **Custom Implementation**: In-memory rate limiter with configurable windows

### Data Validation
- **Input Sanitization**: All inputs validated and sanitized
- **SQL Injection Prevention**: GORM ORM with parameterized queries
- **Account Number Validation**: Strict 13-digit format validation

### Error Handling
- **Graceful Degradation**: Service continues operation even with partial failures
- **Detailed Logging**: Comprehensive error logging with context
- **Validation Reports**: Detailed error reporting for failed validations

## 📊 Validation Process

### Customer Validation
1. **Account Number Format**: Must be exactly 13 digits
2. **Name Matching**: Case-insensitive comparison with canonical list
3. **Canonical Lookup**: Account number must exist in canonical customer list

### Batch Processing
1. **File Reading**: Reads `customers.json`, `sample_customers.csv`, `transactions.json`
2. **CSV Parsing**: Handles CSV format for sample customer data
3. **Batch Creation**: Splits customers into 5 batches of 10 records each
4. **Validation**: Each record validated against canonical list
5. **Storage**: Valid records saved to database, invalid records logged
6. **Reporting**: Generates comprehensive validation report

### Error Detection
The system detects two types of intentional errors:
- **Name Mismatch**: Customer name doesn't match canonical list
- **Account Format Error**: Account number doesn't follow 13-digit format

## 🎯 Rating Calculation

### Formula
```
Final Rating = Count Score + Volume Score + Duration Score + Stability Score
```

### Components
- **Count Score** (25% weight): Based on transaction count (max 50 transactions)
- **Volume Score** (25% weight): Based on total transaction volume (max 100,000)
- **Duration Score** (25% weight): Based on transaction history duration (max 365 days)
- **Stability Score** (25% weight): Based on balance stability ratio

### Synthetic Transactions
For customers without transaction history:
- Generates 5 synthetic transactions over 6 months
- Transaction amounts based on 10% of initial balance
- Ensures no negative balance creation
- Marked with `SYNTHETIC` transaction type

## 📊 Logging

The service includes a comprehensive logging system built on Logrus with the following features:

### Features
- **Structured Logging**: JSON and text formats
- **Multiple Output Destinations**: stdout, file, or both
- **Log Rotation**: Configurable file size and retention
- **Context-Aware Logging**: Request IDs, user information, and more
- **Performance Metrics**: Built-in performance and timing logging
- **Security Logging**: Authentication and security event tracking

### Configuration
```go
logger.InitLoggerWithConfig(&logger.LogConfig{
    Level:      logger.InfoLevel,
    Format:     "json",
    Output:     "stdout",
    FilePath:   "logs/app.log",
    MaxSize:    100, // MB
    MaxBackups: 5,
    MaxAge:     30, // days
    Compress:   true,
    Caller:     true,
    Pretty:     false,
})
```

### Usage Examples
```go
// Basic logging
logger.Log.Info("Application started")

// Structured logging
logger.Log.WithFields(logger.Log.Fields{
    "user_id": "12345",
    "action":  "create_customer",
}).Info("Customer created")

// Convenience functions
logger.LogRequest("POST", "/api/customers", 201, time.Millisecond*200, "user-123")
logger.LogAuthentication("login", "admin", true, "192.168.1.100")
logger.LogPerformance("database_query", time.Millisecond*50, details)
```

For detailed logging documentation, see [docs/LOGGING.md](docs/LOGGING.md).

## 🧪 Testing

### Running Tests
```bash
# Run all tests
go test ./...

# Run specific test packages
go test ./test/auth_usecase_test.go
go test ./test/validation_usecase_test.go
go test ./test/rating_usecase_test.go
go test ./test/transaction_usecase_test.go
```

### Test Coverage
- **Authentication**: Signup, login, JWT token generation
- **Validation**: Customer validation, batch processing, error detection
- **Rating**: Rating calculation, synthetic transaction generation
- **Batch Processing**: 5-batch creation, validation results

## 📁 File Structure

```
salary-advance-loan-service/
├── cmd/
│   ├── server/main.go          # Main server application
│   └── migrate/main.go         # Database migration tool
├── config/
│   └── migration.go            # Migration configuration
├── internal/
│   ├── domain/                 # Business entities
│   │   ├── customer.go         # Customer entity
│   │   ├── transaction.go      # Transaction entity
│   │   ├── rating.go           # Rating entity and calculation
│   │   ├── user.go             # User entity
│   │   ├── validation.go       # Validation logic
│   │   └── batch.go            # Batch processing models
│   ├── repository/             # Data access layer
│   │   ├── customer_repo.go    # Customer repository
│   │   ├── transaction_repo.go # Transaction repository
│   │   ├── rating_repo.go      # Rating repository
│   │   ├── user_repo.go        # User repository
│   │   └── batch_repo.go       # Batch repository
│   ├── usecase/                # Business logic
│   │   ├── auth_usecase.go     # Authentication logic
│   │   ├── customer_usecase.go # Customer operations
│   │   ├── transaction_usecase.go # Transaction operations
│   │   ├── rating_usecase.go   # Rating calculation
│   │   └── batch_usecase.go    # Batch processing
│   ├── delivery/               # HTTP layer
│   │   ├── http/               # HTTP handlers
│   │   ├── middleware/         # Authentication & rate limiting
│   │   └── router/             # Route configuration
│   └── infrastructure/         # External dependencies
│       ├── db/                 # Database connection
│       ├── security/           # JWT & password hashing
│       ├── logger/             # Logging configuration
│       └── limiter/            # Rate limiting
├── test/                       # Unit tests
├── customers.json              # Canonical customer data
├── sample_customers.csv        # Sample data with intentional errors (CSV format)
├── transactions.json          # Transaction history
├── Dockerfile                  # Docker configuration
├── go.mod                      # Go module definition
└── README.md                   # This file
```

## 🚀 Deployment

### Docker Deployment
```bash
# Build image
docker build -t salary-advance-service .

# Run container
docker run -d \
  --name salary-advance-service \
  -p 8080:8080 \
  --env-file .env \
  salary-advance-service
```

### Production Considerations
- Use environment variables for sensitive configuration
- Set up proper database connection pooling
- Configure log aggregation
- Implement health checks
- Set up monitoring and alerting

## 📝 Validation Output Example

```json
{
  "batches": [
    {
      "id": "uuid",
      "batchNumber": 1,
      "status": "completed",
      "totalRecords": 10,
      "validRecords": 10,
      "invalidRecords": 0,
      "processedBy": "admin"
    }
  ],
  "validationResults": [
    {
      "recordIndex": "uuid",
      "verified": true,
      "errors": [],
      "normalizedRecord": {
        "customerName": "MEHADI ALIYE MOHAMMED",
        "accountNo": "1050001035901"
      }
    }
  ],
  "summary": {
    "totalBatches": 5,
    "totalRecords": 52,
    "validRecords": 50,
    "invalidRecords": 2,
    "successRate": 96.15,
    "processingTime": "2.5s"
  }
}
```

## 🎯 Rating Breakdown Example

```json
{
  "customerId": "uuid",
  "finalRating": 8,
  "totalScore": 8.2,
  "scoreBreakdown": {
    "countScore": {
      "rawValue": 15,
      "score": 0.75,
      "maxScore": 2.5,
      "weight": 0.25,
      "description": "Based on number of transactions (max 50 for full score)"
    },
    "volumeScore": {
      "rawValue": 75000,
      "score": 1.875,
      "maxScore": 2.5,
      "weight": 0.25,
      "description": "Based on total transaction volume (max 100,000 for full score)"
    }
  },
  "transactionStats": {
    "totalTransactions": 15,
    "totalVolume": 75000,
    "averageAmount": 5000,
    "durationDays": 180,
    "hasSyntheticData": false
  }
}
```

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests for new functionality
5. Ensure all tests pass
6. Submit a pull request

## 📄 License

This project is licensed under the MIT License.

## 🆘 Support

For questions or support, please contact the development team or create an issue in the repository.
