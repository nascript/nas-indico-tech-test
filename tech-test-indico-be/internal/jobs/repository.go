package jobs

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"tech-test-recruitment/internal/shared"
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

// CreateJob creates a new settlement job
func (r *Repository) CreateJob(ctx context.Context, jobType string, fromDate, toDate time.Time) (*Job, error) {
	jobID := uuid.New()
	const query = `
		INSERT INTO jobs (id, type, status, from_date, to_date, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, now(), now())
		RETURNING id, type, status, from_date, to_date, total, processed, result_path, cancel_requested, error_text, created_at, updated_at
	`

	job := &Job{}
	err := r.db.QueryRow(ctx, query, jobID, jobType, JobStatusQueued, fromDate, toDate).Scan(
		&job.ID,
		&job.Type,
		&job.Status,
		&job.FromDate,
		&job.ToDate,
		&job.Total,
		&job.Processed,
		&job.ResultPath,
		&job.CancelRequested,
		&job.ErrorText,
		&job.CreatedAt,
		&job.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create job: %w", err)
	}

	return job, nil
}

// GetJobByID retrieves a job by ID
func (r *Repository) GetJobByID(ctx context.Context, jobID uuid.UUID) (*Job, error) {
	const query = `
		SELECT id, type, status, from_date, to_date, total, processed, result_path, cancel_requested, error_text, created_at, updated_at
		FROM jobs
		WHERE id = $1
	`

	job := &Job{}
	err := r.db.QueryRow(ctx, query, jobID).Scan(
		&job.ID,
		&job.Type,
		&job.Status,
		&job.FromDate,
		&job.ToDate,
		&job.Total,
		&job.Processed,
		&job.ResultPath,
		&job.CancelRequested,
		&job.ErrorText,
		&job.CreatedAt,
		&job.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, shared.ErrJobNotFound
		}
		return nil, fmt.Errorf("failed to get job: %w", err)
	}

	return job, nil
}

// UpdateJobStatus updates job status
func (r *Repository) UpdateJobStatus(ctx context.Context, jobID uuid.UUID, status string) error {
	const query = `
		UPDATE jobs 
		SET status = $1, updated_at = now() 
		WHERE id = $2
	`

	_, err := r.db.Exec(ctx, query, status, jobID)
	if err != nil {
		return fmt.Errorf("failed to update job status: %w", err)
	}

	return nil
}

// UpdateJobProgress updates job progress
func (r *Repository) UpdateJobProgress(ctx context.Context, jobID uuid.UUID, processed int64) error {
	const query = `
		UPDATE jobs 
		SET processed = $1, updated_at = now() 
		WHERE id = $2
	`

	_, err := r.db.Exec(ctx, query, processed, jobID)
	if err != nil {
		return fmt.Errorf("failed to update job progress: %w", err)
	}

	return nil
}

// UpdateJobTotal updates job total count
func (r *Repository) UpdateJobTotal(ctx context.Context, jobID uuid.UUID, total int64) error {
	const query = `
		UPDATE jobs 
		SET total = $1, updated_at = now() 
		WHERE id = $2
	`

	_, err := r.db.Exec(ctx, query, total, jobID)
	if err != nil {
		return fmt.Errorf("failed to update job total: %w", err)
	}

	return nil
}

// UpdateJobResult updates job result path and status
func (r *Repository) UpdateJobResult(ctx context.Context, jobID uuid.UUID, resultPath string, status string) error {
	const query = `
		UPDATE jobs 
		SET result_path = $1, status = $2, updated_at = now() 
		WHERE id = $3
	`

	_, err := r.db.Exec(ctx, query, resultPath, status, jobID)
	if err != nil {
		return fmt.Errorf("failed to update job result: %w", err)
	}

	return nil
}

// SetJobCancelRequested sets cancel_requested flag
func (r *Repository) SetJobCancelRequested(ctx context.Context, jobID uuid.UUID) error {
	const query = `
		UPDATE jobs 
		SET cancel_requested = true, updated_at = now() 
		WHERE id = $1
	`

	_, err := r.db.Exec(ctx, query, jobID)
	if err != nil {
		return fmt.Errorf("failed to set job cancel requested: %w", err)
	}

	return nil
}

// IsCancelRequested checks if job cancellation is requested
func (r *Repository) IsCancelRequested(ctx context.Context, jobID uuid.UUID) bool {
	const query = `SELECT cancel_requested FROM jobs WHERE id = $1`

	var cancelRequested bool
	err := r.db.QueryRow(ctx, query, jobID).Scan(&cancelRequested)
	if err != nil {
		return false
	}

	return cancelRequested
}

// CountTransactions counts transactions in date range with PAID status
func (r *Repository) CountTransactions(ctx context.Context, fromDate, toDate time.Time) (int64, error) {
	const query = `
		SELECT COUNT(*) 
		FROM transactions 
		WHERE status = $1 AND paid_at BETWEEN $2 AND $3
	`

	var count int64
	err := r.db.QueryRow(ctx, query, TransactionStatusPaid, fromDate, toDate).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count transactions: %w", err)
	}

	return count, nil
}

// FetchTransactionsBatch fetches a batch of transactions using keyset pagination
func (r *Repository) FetchTransactionsBatch(ctx context.Context, fromDate, toDate time.Time, lastID int64, limit int) ([]Transaction, error) {
	const query = `
		SELECT id, merchant_id, amount_cents, fee_cents, paid_at
		FROM transactions
		WHERE status = $1 AND paid_at BETWEEN $2 AND $3 AND id > $4
		ORDER BY id ASC
		LIMIT $5
	`

	rows, err := r.db.Query(ctx, query, TransactionStatusPaid, fromDate, toDate, lastID, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch transactions batch: %w", err)
	}
	defer rows.Close()

	var transactions []Transaction
	for rows.Next() {
		var txn Transaction
		err := rows.Scan(
			&txn.ID,
			&txn.MerchantID,
			&txn.AmountCents,
			&txn.FeeCents,
			&txn.PaidAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan transaction: %w", err)
		}
		txn.Status = TransactionStatusPaid
		transactions = append(transactions, txn)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating transactions: %w", err)
	}

	return transactions, nil
}

// DeleteSettlementsByPeriod deletes settlements in the given period (for idempotent upsert)
func (r *Repository) DeleteSettlementsByPeriod(ctx context.Context, fromDate, toDate time.Time) error {
	const query = `DELETE FROM settlements WHERE date BETWEEN $1 AND $2`

	_, err := r.db.Exec(ctx, query, fromDate, toDate)
	if err != nil {
		return fmt.Errorf("failed to delete settlements by period: %w", err)
	}

	return nil
}

// UpsertSettlements performs idempotent upsert of settlements
func (r *Repository) UpsertSettlements(ctx context.Context, settlements map[SettlementKey]SettlementAccumulator, uniqueRunID uuid.UUID) error {
	const query = `
		INSERT INTO settlements (merchant_id, date, gross_cents, fee_cents, net_cents, txn_count, generated_at, unique_run_id)
		VALUES ($1, $2, $3, $4, $5, $6, now(), $7)
		ON CONFLICT (merchant_id, date)
		DO UPDATE SET
			gross_cents = EXCLUDED.gross_cents,
			fee_cents = EXCLUDED.fee_cents,
			net_cents = EXCLUDED.net_cents,
			txn_count = EXCLUDED.txn_count,
			generated_at = now(),
			unique_run_id = EXCLUDED.unique_run_id
	`

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	for key, acc := range settlements {
		_, err := tx.Exec(ctx, query,
			key.MerchantID,
			key.Date,
			acc.GrossCents,
			acc.FeeCents,
			acc.NetCents,
			acc.TxnCount,
			uniqueRunID,
		)
		if err != nil {
			return fmt.Errorf("failed to upsert settlement: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit settlements: %w", err)
	}

	return nil
}