# Fix for Prepared Statement Cache Error

## Problem
The error `prepared statement "stmtcache_..." already exists` occurs when GORM tries to create the same prepared statement multiple times in the same database session.

## Solution Applied
1. **Enhanced database configuration** in `internal/infrastructure/db/postgres.go`:
   - Explicitly disabled prepared statement caching
   - Added connection pool configuration
   - Added proper connection cleanup in migration

## Steps to Fix

### 1. Restart Your Application
The prepared statement cache is session-based, so restarting your application will clear it:

```bash
# Stop your current application
# Then restart it
go run cmd/server/main.go
```

### 2. Clear Database Connections (if needed)
If the issue persists, you can clear all database connections:

```bash
# Connect to your PostgreSQL database
psql -h localhost -U postgres -d salary_advance_db

# Clear all prepared statements
DEALLOCATE ALL;

# Exit
\q
```

### 3. Run Fresh Migration
```bash
# Run migration with fresh connection
go run config/migrate/main.go
```

### 4. Test the Batch Processing
```bash
# Test the batch processing endpoint
curl -X POST http://localhost:8080/api/admin/batches/process \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -H "Content-Type: application/json"
```

## Alternative Solution (if issue persists)

If you continue to have issues, you can add this to your main.go to ensure clean database connections:

```go
// Add this to your main.go before starting the server
func init() {
    // Clear any existing prepared statements
    if db, err := db.NewPostgresDBFromEnv(); err == nil {
        if sqlDB, err := db.DB(); err == nil {
            sqlDB.Close()
        }
    }
}
```

## Root Cause
This error typically occurs when:
1. Multiple database connections are created
2. The same prepared statement is created multiple times
3. Database connections are not properly closed
4. GORM's prepared statement cache conflicts

## Prevention
The updated configuration now:
- Disables prepared statement caching
- Properly manages connection pools
- Closes connections after migration
- Prevents foreign key constraint issues during migration

Try restarting your application first - this should resolve the prepared statement cache issue.
