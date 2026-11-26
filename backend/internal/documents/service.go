package documents

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"mime"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/B-Shresth12/DocuMind/backend/internal/storage"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

var (
	ErrWorkspaceAccessDenied = errors.New("workspace access denied")
	ErrDocumentNotFound      = errors.New("document not found")
	ErrDocumentAccessDenied  = errors.New("document access denied")
	ErrInvalidDocumentRole   = errors.New("insufficient document permissions")
)

type DocumentService struct {
	DB      *gorm.DB
	Storage storage.Storage
}

// Check whether a user belongs to a workspace and retrieve their role.
func (s *DocumentService) workspaceRole(
	ctx context.Context,
	workspaceID uuid.UUID,
	userID uuid.UUID,
) (string, error) {
	var role string

	err := s.DB.WithContext(ctx).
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
		return "", ErrWorkspaceAccessDenied
	}

	return role, nil
}

func canUpload(role string) bool {
	return role == "owner" || role == "admin" || role == "editor"
}

func canDelete(role string) bool {
	return role == "owner" || role == "admin" || role == "editor"
}

// LIST DOCUMENTS

func (s *DocumentService) WorkspaceDocuments(
	ctx context.Context,
	workspaceID uuid.UUID,
	userID uuid.UUID,
) ([]Document, error) {
	_, err := s.workspaceRole(ctx, workspaceID, userID)
	if err != nil {
		return nil, err
	}

	var documents []Document

	err = s.DB.WithContext(ctx).
		Where("workspace_id = ?", workspaceID).
		Order("created_at DESC").
		Find(&documents).Error

	if err != nil {
		return nil, err
	}

	return documents, nil
}

// UPLOAD DOCUMENT

func (s *DocumentService) UploadDocument(
	ctx context.Context,
	request UploadedDocumentRequest,
	userID uuid.UUID,
	file io.Reader,
) (*Document, error) {
	if err := request.Validate(); err != nil {
		return nil, err
	}

	role, err := s.workspaceRole(ctx, request.WorkspaceID, userID)
	if err != nil {
		return nil, err
	}

	if !canUpload(role) {
		return nil, ErrInvalidDocumentRole
	}

	documentID := uuid.New()

	extension := strings.ToLower(filepath.Ext(request.Filename))

	// Storage keys must use forward slashes on every operating system.
	storagePath := path.Join(
		request.WorkspaceID.String(),
		documentID.String()+extension,
	)

	hasher := sha256.New()
	reader := io.TeeReader(file, hasher)

	// Upload the file and calculate its checksum simultaneously.
	if err := s.Storage.Upload(ctx, storagePath, reader); err != nil {
		return nil, fmt.Errorf("upload document to storage: %w", err)
	}

	checksum := hex.EncodeToString(hasher.Sum(nil))

	document := &Document{
		ID:          documentID,
		WorkspaceID: request.WorkspaceID,
		UploadedBy:  userID,
		Name:        request.Filename,
		StoragePath: storagePath,
		MimeType:    request.MimeType,
		Size:        request.Size,
		Checksum:    checksum,
		Status:      "uploaded",
	}

	if err := s.DB.WithContext(ctx).Create(document).Error; err != nil {
		// Use a fresh context for cleanup because the request may be cancelled.
		cleanupCtx, cancel := context.WithTimeout(
			context.Background(),
			10*time.Second,
		)
		defer cancel()

		if cleanupErr := s.Storage.Delete(cleanupCtx, storagePath); cleanupErr != nil {
			return nil, fmt.Errorf(
				"save document metadata: %w; cleanup uploaded file: %v",
				err,
				cleanupErr,
			)
		}

		return nil, fmt.Errorf("save document metadata: %w", err)
	}

	return document, nil
}

// GET DOCUMENT DETAILS

func (s *DocumentService) GetDocument(
	ctx context.Context,
	documentID uuid.UUID,
	userID uuid.UUID,
) (*Document, error) {
	var document Document

	err := s.DB.WithContext(ctx).
		Where("id = ?", documentID).
		First(&document).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrDocumentNotFound
	}

	if err != nil {
		return nil, err
	}

	_, err = s.workspaceRole(ctx, document.WorkspaceID, userID)
	if err != nil {
		return nil, err
	}

	return &document, nil
}

// DOWNLOAD DOCUMENT

func (s *DocumentService) DownloadDocument(
	ctx context.Context,
	documentID uuid.UUID,
	userID uuid.UUID,
) (*Document, io.ReadCloser, error) {
	document, err := s.GetDocument(ctx, documentID, userID)
	if err != nil {
		return nil, nil, err
	}

	file, err := s.Storage.Get(ctx, document.StoragePath)
	if err != nil {
		return nil, nil, fmt.Errorf("retrieve document from storage: %w", err)
	}

	return document, file, nil
}

// DELETE DOCUMENT

func (s *DocumentService) DeleteDocument(
	ctx context.Context,
	documentID uuid.UUID,
	userID uuid.UUID,
) error {
	document, err := s.GetDocument(ctx, documentID, userID)
	if err != nil {
		return err
	}

	role, err := s.workspaceRole(ctx, document.WorkspaceID, userID)
	if err != nil {
		return err
	}

	if !canDelete(role) {
		return ErrInvalidDocumentRole
	}

	// Delete the physical file first.
	if err := s.Storage.Delete(ctx, document.StoragePath); err != nil {
		return fmt.Errorf("delete document from storage: %w", err)
	}

	// Then soft-delete the metadata.
	if err := s.DB.WithContext(ctx).Delete(document).Error; err != nil {
		return fmt.Errorf("delete document metadata: %w", err)
	}

	return nil
}

// Utility for download filename handling.
func documentContentDisposition(filename string) string {
	value := mime.FormatMediaType(
		"attachment",
		map[string]string{"filename": filepath.Base(filename)},
	)

	if value == "" {
		return `attachment`
	}

	return value
}
