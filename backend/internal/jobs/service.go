package jobs

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/B-Shresth12/DocuMind/backend/internal/documents"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrDocumentNotFound  = errors.New("document not found")
	ErrJobNotFound       = errors.New("job not found")
	ErrWorkspaceDenied   = errors.New("workspace access denied")
	ErrInvalidJobRole    = errors.New("insufficient permissions")
	ErrActiveJobExists   = errors.New("document already has an active job")
	ErrJobNotRetryable   = errors.New("job cannot be retried")
	ErrMaxRetriesReached = errors.New("maximum attempts reached")
)

type JobService struct {
	DB *gorm.DB
}

func (s *JobService) workspaceRole(
	ctx context.Context,
	tx *gorm.DB,
	workspaceID uuid.UUID,
	userID uuid.UUID,
) (string, error) {
	var role string

	err := tx.WithContext(ctx).
		Table("workspace_members").
		Select("role").
		Where(
			"workspace_id = ? AND user_id = ?",
			workspaceID,
			userID,
		).
		Scan(&role).Error

	if err != nil {
		return "", err
	}

	if role == "" {
		return "", ErrWorkspaceDenied
	}

	return role, nil
}

func canProcess(role string) bool {
	return role == "owner" ||
		role == "admin" ||
		role == "editor"
}

// CREATE DOCUMENT PROCESSING JOB

func (s *JobService) CreateDocumentJob(
	ctx context.Context,
	documentID uuid.UUID,
	userID uuid.UUID,
) (*DocumentJob, error) {
	var job DocumentJob

	err := s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var document documents.Document

		// Lock the document row to prevent simultaneous job creation.
		if err := tx.Clauses(clause.Locking{
			Strength: "UPDATE",
		}).First(&document, "id = ?", documentID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrDocumentNotFound
			}
			return err
		}

		role, err := s.workspaceRole(
			ctx,
			tx,
			document.WorkspaceID,
			userID,
		)
		if err != nil {
			return err
		}

		if !canProcess(role) {
			return ErrInvalidJobRole
		}

		// A document cannot have two active processing jobs.
		var activeJob DocumentJob

		err = tx.Where(
			"document_id = ? AND status IN ?",
			documentID,
			[]string{
				JobStatusQueued,
				JobStatusProcessing,
			},
		).First(&activeJob).Error

		if err == nil {
			return ErrActiveJobExists
		}

		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}

		job = DocumentJob{
			ID:          uuid.New(),
			DocumentID:  document.ID,
			WorkspaceID: document.WorkspaceID,
			CreatedBy:   userID,
			JobType:     JobTypeOCR,
			Status:      JobStatusQueued,
			Attempts:    0,
			MaxAttempts: DefaultMaxAttempts,
		}

		if err := tx.Create(&job).Error; err != nil {
			return err
		}

		if err := tx.Model(&document).
			Update("status", JobStatusQueued).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("create document job: %w", err)
	}

	return &job, nil
}

// LIST DOCUMENT PROCESSING JOBS

func (s *JobService) DocumentJobs(
	ctx context.Context,
	documentID uuid.UUID,
	userID uuid.UUID,
) ([]DocumentJob, error) {
	var document documents.Document

	err := s.DB.WithContext(ctx).
		First(&document, "id = ?", documentID).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrDocumentNotFound
	}

	if err != nil {
		return nil, err
	}

	_, err = s.workspaceRole(
		ctx,
		s.DB,
		document.WorkspaceID,
		userID,
	)
	if err != nil {
		return nil, err
	}

	var jobs []DocumentJob

	err = s.DB.WithContext(ctx).
		Where("document_id = ?", documentID).
		Order("created_at DESC").
		Find(&jobs).Error

	if err != nil {
		return nil, err
	}

	return jobs, nil
}

// GET JOB DETAILS

func (s *JobService) GetJob(
	ctx context.Context,
	jobID uuid.UUID,
	userID uuid.UUID,
) (*DocumentJob, error) {
	var job DocumentJob

	err := s.DB.WithContext(ctx).
		First(&job, "id = ?", jobID).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrJobNotFound
	}

	if err != nil {
		return nil, err
	}

	_, err = s.workspaceRole(
		ctx,
		s.DB,
		job.WorkspaceID,
		userID,
	)
	if err != nil {
		return nil, err
	}

	return &job, nil
}

// RETRY FAILED JOB

func (s *JobService) RetryJob(
	ctx context.Context,
	jobID uuid.UUID,
	userID uuid.UUID,
) (*DocumentJob, error) {
	var job DocumentJob

	err := s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{
			Strength: "UPDATE",
		}).First(&job, "id = ?", jobID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrJobNotFound
			}
			return err
		}

		role, err := s.workspaceRole(
			ctx,
			tx,
			job.WorkspaceID,
			userID,
		)
		if err != nil {
			return err
		}

		if !canProcess(role) {
			return ErrInvalidJobRole
		}

		if job.Status != JobStatusFailed {
			return ErrJobNotRetryable
		}

		if job.Attempts >= job.MaxAttempts {
			return ErrMaxRetriesReached
		}

		job.Status = JobStatusQueued
		job.Attempts = 0
		job.RetryCount++
		job.ErrorMessage = ""
		job.StartedAt = nil
		job.CompletedAt = nil

		if err := tx.Save(&job).Error; err != nil {
			return err
		}

		if err := tx.Model(&documents.Document{}).
			Where("id = ?", job.DocumentID).
			Update("status", JobStatusQueued).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("retry document job: %w", err)
	}

	return &job, nil
}

// Mark these imports and methods available for the future worker.
var _ = time.Time{}
