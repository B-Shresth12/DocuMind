package documents

import (
	"errors"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
)

const (
	MaxDocumentSize   = 20 << 20 // 20 MiB
	MaxFilenameLength = 255
)

var allowedExtensions = map[string]bool{
	".pdf":  true,
	".docx": true,
	".txt":  true,
	".png":  true,
	".jpg":  true,
	".jpeg": true,
}

type UploadedDocumentRequest struct {
	WorkspaceID uuid.UUID
	Filename    string
	Size        int64
	MimeType    string
}

func (r *UploadedDocumentRequest) Validate() error {
	if r.WorkspaceID == uuid.Nil {
		return errors.New("workspace ID is required")
	}

	r.Filename = strings.TrimSpace(filepath.Base(r.Filename))

	if r.Filename == "" || r.Filename == "." {
		return errors.New("filename is required")
	}

	if len(r.Filename) > MaxFilenameLength {
		return errors.New("filename must not exceed 255 characters")
	}

	if r.Size <= 0 {
		return errors.New("file cannot be empty")
	}

	if r.Size > MaxDocumentSize {
		return errors.New("file size exceeds the 20 MB limit")
	}

	extension := strings.ToLower(filepath.Ext(r.Filename))

	if !allowedExtensions[extension] {
		return errors.New("unsupported file format")
	}

	return nil
}
