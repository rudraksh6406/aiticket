package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/google/uuid"
)

// ExportManager handles async CSV export jobs.
// In production: uploads to S3 with signed URLs.
// For MVP/demo: writes to local exports/ directory.
type ExportManager struct {
	mu   sync.Mutex
	jobs map[string]*ExportJob
}

func NewExportManager() *ExportManager {
	os.MkdirAll("exports", 0755)
	return &ExportManager{
		jobs: make(map[string]*ExportJob),
	}
}

// CreateExportJob creates a new async export job and processes it in background.
func (em *ExportManager) CreateExportJob(userID string, tickets []Ticket) *ExportJob {
	jobID := "EXP_" + uuid.New().String()[:8]
	job := &ExportJob{
		ID:     jobID,
		UserID: userID,
		Status: "processing",
	}

	em.mu.Lock()
	em.jobs[jobID] = job
	em.mu.Unlock()

	// Process in background (async pattern per tech spec)
	go func() {
		filename := fmt.Sprintf("TKT_EXPORT_%s.csv", jobID)
		filePath := filepath.Join("exports", filename)

		err := createTicketCSV(tickets, filePath)

		em.mu.Lock()
		defer em.mu.Unlock()

		if err != nil {
			job.Status = "failed"
			return
		}

		expiresAt := time.Now().Add(24 * time.Hour)
		job.Status = "completed"
		job.TotalRows = len(tickets)
		// In production: upload to S3 and return signed URL
		// For MVP: serve from local path
		job.DownloadURL = fmt.Sprintf("/exports/%s", filename)
		job.ExpiresAt = &expiresAt
	}()

	return job
}

// GetJob returns the current state of an export job.
func (em *ExportManager) GetJob(jobID string) *ExportJob {
	em.mu.Lock()
	defer em.mu.Unlock()
	return em.jobs[jobID]
}

// createTicketCSV writes tickets to a CSV file with all relevant columns.
func createTicketCSV(tickets []Ticket, filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Header row per tech spec fields
	header := []string{
		"Ticket ID", "Freshdesk ID", "Merchant ID", "Merchant Name",
		"Bank ID", "Subject", "Issue Type", "Status", "Priority",
		"Owner", "Assigned To", "Created At", "Updated At",
		"SLA Due At", "SLA Breached",
	}
	if err := writer.Write(header); err != nil {
		return err
	}

	for _, t := range tickets {
		slaDue := ""
		slaBreach := "No"
		if t.SLA != nil {
			slaDue = t.SLA.DueAt.Format(time.RFC3339)
			if t.SLA.IsBreached {
				slaBreach = "Yes"
			}
		}

		row := []string{
			t.ID, t.FreshdeskID, t.MerchantID, t.MerchantName,
			t.BankID, t.Subject, t.IssueType, t.Status, t.Priority,
			t.Owner, t.AssignedTo,
			t.CreatedAt.Format(time.RFC3339), t.UpdatedAt.Format(time.RFC3339),
			slaDue, slaBreach,
		}
		if err := writer.Write(row); err != nil {
			return err
		}
	}
	return nil
}
