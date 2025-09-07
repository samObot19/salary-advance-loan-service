# Fix for Batch Processing Foreign Key Constraint Error

## Problem
The error `ERROR: insert or update on table "validation_results" violates foreign key constraint "fk_batches_validation_results"` occurs because we're trying to create validation results before the batch is saved to the database.

## Solution Applied
1. **Reordered operations** in `internal/usecase/batch_usecase.go`:
   - First: Save the batch to the database
   - Then: Create validation results that reference the batch

2. **Updated foreign key constraint** in `internal/domain/batch.go`:
   - Added explicit cascade delete constraint

## Steps to Fix

### 1. Run Database Migration
Make sure your database schema is up to date:

```bash
# Run the migration
go run config/migrate/main.go
```

### 2. Test the Fix
The batch processing should now work correctly. The key changes made:

- **Before**: Validation results were created before the batch existed in the database
- **After**: Batch is created first, then validation results are created with proper foreign key references

### 3. Expected Behavior
When you call the batch processing endpoint:
- 5 batches will be created (10 records each, last batch has 12)
- Each batch will be saved to the database first
- Validation results will be created for each record
- Valid customers will be saved to the customer table
- Invalid records will be marked as `verified=false` but still saved

### 4. Test the Endpoint
```bash
# Make sure you're authenticated first
curl -X POST http://localhost:8080/api/admin/batches/process \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -H "Content-Type: application/json"
```

## Files Modified
1. `internal/usecase/batch_usecase.go` - Fixed operation order
2. `internal/domain/batch.go` - Updated foreign key constraint

The fix ensures that the foreign key relationship is properly maintained by creating the parent record (batch) before creating child records (validation results).
