-- Drop indexes
DROP INDEX IF EXISTS idx_jobs_type;
DROP INDEX IF EXISTS idx_jobs_status;
DROP INDEX IF EXISTS idx_txn_status_paidat;
DROP INDEX IF EXISTS idx_txn_status;
DROP INDEX IF EXISTS idx_txn_paidat;

-- Drop tables in reverse order
DROP TABLE IF EXISTS jobs;
DROP TABLE IF EXISTS settlements;
DROP TABLE IF EXISTS transactions;
DROP TABLE IF EXISTS orders;
DROP TABLE IF EXISTS products;