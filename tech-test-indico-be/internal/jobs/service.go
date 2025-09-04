package jobs

import (
	"context"
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	"github.com/google/uuid"
	"tech-test-recruitment/internal/shared"
)

type Service struct {
	repo       *Repository
	workers    int
	batchSize  int
	csvDir     string
	runningJobs sync.Map // jobID -> context.CancelFunc
}

func NewService(repo *Repository, workers, batchSize int, csvDir string) *Service {
	return &Service{
		repo:      repo,
		workers:   workers,
		batchSize: batchSize,
		csvDir:    csvDir,
	}
}

// CreateSettlementJob creates a new settlement job and starts processing
func (s *Service) CreateSettlementJob(ctx context.Context, fromDate, toDate time.Time) (*Job, error) {
	// Create job record
	job, err := s.repo.CreateJob(ctx, JobTypeSettlement, fromDate, toDate)
	if err != nil {
		return nil, err
	}

	// Start processing asynchronously
	go s.processSettlementJob(job)

	return job, nil
}

// GetJobByID retrieves a job by ID
func (s *Service) GetJobByID(ctx context.Context, jobID uuid.UUID) (*Job, error) {
	return s.repo.GetJobByID(ctx, jobID)
}

// CancelJob cancels a running job
func (s *Service) CancelJob(ctx context.Context, jobID uuid.UUID) error {
	// Check if job exists
	job, err := s.repo.GetJobByID(ctx, jobID)
	if err != nil {
		return err
	}

	// Only allow cancellation of queued or running jobs
	if job.Status != JobStatusQueued && job.Status != JobStatusRunning {
		return shared.NewAppError(shared.ErrCodeJobCancelled, "job cannot be cancelled in current status", nil)
	}

	// Set cancel requested flag
	err = s.repo.SetJobCancelRequested(ctx, jobID)
	if err != nil {
		return err
	}

	// Cancel the running context if exists
	if cancelFunc, exists := s.runningJobs.Load(jobID); exists {
		if cancel, ok := cancelFunc.(context.CancelFunc); ok {
			cancel()
		}
	}

	return nil
}

// processSettlementJob processes a settlement job with worker pool
func (s *Service) processSettlementJob(job *Job) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Store cancel function for potential cancellation
	s.runningJobs.Store(job.ID, cancel)
	defer s.runningJobs.Delete(job.ID)

	// Update job status to running
	err := s.repo.UpdateJobStatus(ctx, job.ID, JobStatusRunning)
	if err != nil {
		fmt.Printf("Failed to update job status to running: %v\n", err)
		return
	}

	// Count total transactions
	total, err := s.repo.CountTransactions(ctx, job.FromDate, job.ToDate)
	if err != nil {
		s.failJob(ctx, job.ID, fmt.Sprintf("Failed to count transactions: %v", err))
		return
	}

	// Update total count
	err = s.repo.UpdateJobTotal(ctx, job.ID, total)
	if err != nil {
		s.failJob(ctx, job.ID, fmt.Sprintf("Failed to update job total: %v", err))
		return
	}

	if total == 0 {
		// Check for cancellation before completing
		if s.repo.IsCancelRequested(ctx, job.ID) {
			s.repo.UpdateJobStatus(ctx, job.ID, JobStatusCancelled)
			return
		}

		// No transactions to process, complete immediately
		resultPath := s.generateEmptyCSV(job.ID)
		err = s.repo.UpdateJobResult(ctx, job.ID, resultPath, JobStatusCompleted)
		if err != nil {
			s.failJob(ctx, job.ID, fmt.Sprintf("Failed to update job result: %v", err))
		}
		return
	}

	// Check for cancellation before processing
	if s.repo.IsCancelRequested(ctx, job.ID) {
		s.repo.UpdateJobStatus(ctx, job.ID, JobStatusCancelled)
		return
	}

	// Process transactions with worker pool
	err = s.processTransactionsWithWorkerPool(ctx, job)
	if err != nil {
		if s.repo.IsCancelRequested(ctx, job.ID) {
			s.repo.UpdateJobStatus(ctx, job.ID, JobStatusCancelled)
		} else {
			s.failJob(ctx, job.ID, err.Error())
		}
		return
	}

	// Check for cancellation before completing
	if s.repo.IsCancelRequested(ctx, job.ID) {
		s.repo.UpdateJobStatus(ctx, job.ID, JobStatusCancelled)
		return
	}

	// Mark job as completed
	err = s.repo.UpdateJobStatus(ctx, job.ID, JobStatusCompleted)
	if err != nil {
		fmt.Printf("Failed to update job status to completed: %v\n", err)
	}
}

// processTransactionsWithWorkerPool processes transactions using worker pool pattern
func (s *Service) processTransactionsWithWorkerPool(ctx context.Context, job *Job) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	batchChan := make(chan []Transaction, s.workers)
	errorChan := make(chan error, s.workers+1)
	done := make(chan bool)

	// Global settlements map
	globalSettlements := make(map[SettlementKey]SettlementAccumulator)
	var settlementMutex sync.Mutex

	// Progress tracking
	progress := &JobProgress{}

	// Start workers
	var wg sync.WaitGroup
	for i := 0; i < s.workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			s.worker(ctx, job.ID, batchChan, &settlementMutex, globalSettlements, progress, errorChan)
		}()
	}

	// Start cancellation checker goroutine
	go func() {
		ticker := time.NewTicker(100 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if s.repo.IsCancelRequested(ctx, job.ID) {
					cancel() // Cancel the context
					return
				}
			}
		}
	}()

	// Start batch producer
	go func() {
		defer close(batchChan)
		s.produceBatches(ctx, job, batchChan, errorChan)
	}()

	// Wait for workers to complete
	go func() {
		wg.Wait()
		close(done)
	}()

	// Progress updater
	progressTicker := time.NewTicker(1 * time.Second)
	defer progressTicker.Stop()

	// Wait for completion or error
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case err := <-errorChan:
			return err
		case <-progressTicker.C:
			// Update progress periodically
			currentProgress := progress.Get()
			s.repo.UpdateJobProgress(ctx, job.ID, currentProgress)
		case <-done:
			// All workers completed, do final progress update
			currentProgress := progress.Get()
			s.repo.UpdateJobProgress(ctx, job.ID, currentProgress)
			// Generate CSV
			return s.generateSettlementCSV(ctx, job.ID, globalSettlements)
		}
	}
}

// produceBatches produces batches of transactions for workers
func (s *Service) produceBatches(ctx context.Context, job *Job, batchChan chan<- []Transaction, errorChan chan<- error) {
	var lastID int64 = 0

	for {
		// Check for cancellation
		if s.repo.IsCancelRequested(ctx, job.ID) {
			// Update job status to cancelled
			s.repo.UpdateJobStatus(ctx, job.ID, JobStatusCancelled)
			return
		}

		select {
		case <-ctx.Done():
			return
		default:
		}

		// Fetch batch
		batch, err := s.repo.FetchTransactionsBatch(ctx, job.FromDate, job.ToDate, lastID, s.batchSize)
		if err != nil {
			errorChan <- fmt.Errorf("failed to fetch batch: %w", err)
			return
		}

		if len(batch) == 0 {
			// No more transactions
			return
		}

		// Send batch to workers
		select {
		case batchChan <- batch:
			lastID = batch[len(batch)-1].ID
		case <-ctx.Done():
			return
		}
	}
}

// worker processes batches of transactions
func (s *Service) worker(ctx context.Context, jobID uuid.UUID, batchChan <-chan []Transaction, 
	mutex *sync.Mutex, globalSettlements map[SettlementKey]SettlementAccumulator, 
	progress *JobProgress, errorChan chan<- error) {

	for {
		select {
		case <-ctx.Done():
			return
		case batch, ok := <-batchChan:
			if !ok {
				return // Channel closed
			}

			// Check for cancellation
			if s.repo.IsCancelRequested(ctx, jobID) {
				// Update job status to cancelled
				s.repo.UpdateJobStatus(ctx, jobID, JobStatusCancelled)
				return
			}

			// Process batch locally
			localSettlements := s.processBatch(batch)

			// Merge with global settlements
			mutex.Lock()
			for key, acc := range localSettlements {
				if existing, exists := globalSettlements[key]; exists {
					existing.Add(acc)
					globalSettlements[key] = existing
				} else {
					globalSettlements[key] = acc
				}
			}
			mutex.Unlock()

			// Update progress
			progress.Add(int64(len(batch)))
		}
	}
}

// processBatch processes a batch of transactions and returns local settlements
func (s *Service) processBatch(transactions []Transaction) map[SettlementKey]SettlementAccumulator {
	localSettlements := make(map[SettlementKey]SettlementAccumulator)

	for _, txn := range transactions {
		// Extract date (day) from paid_at
		date := time.Date(txn.PaidAt.Year(), txn.PaidAt.Month(), txn.PaidAt.Day(), 0, 0, 0, 0, txn.PaidAt.Location())
		key := SettlementKey{
			MerchantID: txn.MerchantID,
			Date:       date,
		}

		acc := localSettlements[key]
		acc.GrossCents += txn.AmountCents
		acc.FeeCents += txn.FeeCents
		acc.NetCents += txn.AmountCents - txn.FeeCents
		acc.TxnCount++
		localSettlements[key] = acc
	}

	return localSettlements
}

// generateSettlementCSV generates CSV file from settlements
func (s *Service) generateSettlementCSV(ctx context.Context, jobID uuid.UUID, settlements map[SettlementKey]SettlementAccumulator) error {
	// Create CSV file
	filename := fmt.Sprintf("settlement_%s.csv", jobID.String())
	filePath := filepath.Join(s.csvDir, filename)

	file, err := os.Create(filePath)
	if err != nil {
		return fmt.Errorf("failed to create CSV file: %w", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Write header
	header := []string{"merchant_id", "date", "gross_cents", "fee_cents", "net_cents", "txn_count"}
	if err := writer.Write(header); err != nil {
		return fmt.Errorf("failed to write CSV header: %w", err)
	}

	// Write settlements
	uniqueRunID := uuid.New()
	for key, acc := range settlements {
		record := []string{
			key.MerchantID,
			key.Date.Format("2006-01-02"),
			strconv.FormatInt(acc.GrossCents, 10),
			strconv.FormatInt(acc.FeeCents, 10),
			strconv.FormatInt(acc.NetCents, 10),
			strconv.Itoa(acc.TxnCount),
		}
		if err := writer.Write(record); err != nil {
			return fmt.Errorf("failed to write CSV record: %w", err)
		}
	}

	// Upsert settlements to database
	err = s.repo.UpsertSettlements(ctx, settlements, uniqueRunID)
	if err != nil {
		return fmt.Errorf("failed to upsert settlements: %w", err)
	}

	// Update job with result path
	err = s.repo.UpdateJobResult(ctx, jobID, filePath, JobStatusCompleted)
	if err != nil {
		return fmt.Errorf("failed to update job result: %w", err)
	}

	return nil
}

// generateEmptyCSV generates an empty CSV file for jobs with no transactions
func (s *Service) generateEmptyCSV(jobID uuid.UUID) string {
	filename := fmt.Sprintf("settlement_%s.csv", jobID.String())
	filePath := filepath.Join(s.csvDir, filename)

	file, err := os.Create(filePath)
	if err != nil {
		return ""
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Write only header
	header := []string{"merchant_id", "date", "gross_cents", "fee_cents", "net_cents", "txn_count"}
	writer.Write(header)

	return filePath
}

// failJob marks job as failed with error message
func (s *Service) failJob(ctx context.Context, jobID uuid.UUID, errorMsg string) {
	query := `UPDATE jobs SET status = $1, error_text = $2, updated_at = now() WHERE id = $3`
	s.repo.db.Exec(ctx, query, JobStatusFailed, errorMsg, jobID)
}