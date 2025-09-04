package jobs

import (
	"sync/atomic"
	"time"

	"github.com/google/uuid"
)

// Job represents a settlement job
type Job struct {
	ID              uuid.UUID `json:"id" db:"id"`
	Type            string    `json:"type" db:"type"`
	Status          string    `json:"status" db:"status"`
	FromDate        time.Time `json:"from_date" db:"from_date"`
	ToDate          time.Time `json:"to_date" db:"to_date"`
	Total           int64     `json:"total" db:"total"`
	Processed       int64     `json:"processed" db:"processed"`
	ResultPath      *string   `json:"result_path" db:"result_path"`
	CancelRequested bool      `json:"cancel_requested" db:"cancel_requested"`
	ErrorText       *string   `json:"error_text" db:"error_text"`
	CreatedAt       time.Time `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time `json:"updated_at" db:"updated_at"`
}

// Transaction represents a transaction for settlement processing
type Transaction struct {
	ID          int64     `json:"id" db:"id"`
	MerchantID  string    `json:"merchant_id" db:"merchant_id"`
	AmountCents int64     `json:"amount_cents" db:"amount_cents"`
	FeeCents    int64     `json:"fee_cents" db:"fee_cents"`
	Status      string    `json:"status" db:"status"`
	PaidAt      time.Time `json:"paid_at" db:"paid_at"`
}

// Settlement represents a settlement record
type Settlement struct {
	ID          int64     `json:"id" db:"id"`
	MerchantID  string    `json:"merchant_id" db:"merchant_id"`
	Date        time.Time `json:"date" db:"date"`
	GrossCents  int64     `json:"gross_cents" db:"gross_cents"`
	FeeCents    int64     `json:"fee_cents" db:"fee_cents"`
	NetCents    int64     `json:"net_cents" db:"net_cents"`
	TxnCount    int       `json:"txn_count" db:"txn_count"`
	GeneratedAt time.Time `json:"generated_at" db:"generated_at"`
	UniqueRunID uuid.UUID `json:"unique_run_id" db:"unique_run_id"`
}

// CreateSettlementJobRequest represents the request to create a settlement job
type CreateSettlementJobRequest struct {
	From string `json:"from" binding:"required"`
	To   string `json:"to" binding:"required"`
}

// JobStatus constants
const (
	JobStatusQueued    = "QUEUED"
	JobStatusRunning   = "RUNNING"
	JobStatusCompleted = "COMPLETED"
	JobStatusFailed    = "FAILED"
	JobStatusCancelled = "CANCELLED"
)

// JobType constants
const (
	JobTypeSettlement = "SETTLEMENT"
)

// TransactionStatus constants
const (
	TransactionStatusPaid = "PAID"
)

// SettlementKey represents a unique key for settlement aggregation
type SettlementKey struct {
	MerchantID string
	Date       time.Time
}

// SettlementAccumulator represents accumulated settlement data
type SettlementAccumulator struct {
	GrossCents int64
	FeeCents   int64
	NetCents   int64
	TxnCount   int
}

// Add adds another accumulator to this one
func (a *SettlementAccumulator) Add(other SettlementAccumulator) {
	a.GrossCents += other.GrossCents
	a.FeeCents += other.FeeCents
	a.NetCents += other.NetCents
	a.TxnCount += other.TxnCount
}

// JobProgress represents atomic progress tracking
type JobProgress struct {
	processed int64
}

// Add atomically adds to the processed count
func (p *JobProgress) Add(delta int64) {
	atomic.AddInt64(&p.processed, delta)
}

// Get atomically gets the current processed count
func (p *JobProgress) Get() int64 {
	return atomic.LoadInt64(&p.processed)
}

// Set atomically sets the processed count
func (p *JobProgress) Set(value int64) {
	atomic.StoreInt64(&p.processed, value)
}