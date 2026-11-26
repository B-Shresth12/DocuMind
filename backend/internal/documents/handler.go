package documents

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/B-Shresth12/DocuMind/backend/response"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type DocumentHandler struct {
	Service *DocumentService
}

// LIST DOCUMENTS

func (h *DocumentHandler) ListDocuments(c *gin.Context) {
	workspaceID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid workspace ID",
		})
		return
	}

	userID, err := uuid.Parse(c.GetString("user_id"))
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Unauthenticated",
		})
		return
	}

	documents, err := h.Service.WorkspaceDocuments(
		c.Request.Context(),
		workspaceID,
		userID,
	)

	if err != nil {
		h.handleServiceError(c, err, "Failed to retrieve documents")
		return
	}

	response.Data(
		c,
		http.StatusOK,
		"Documents fetched successfully",
		gin.H{"documents": documents},
	)
}

// UPLOAD DOCUMENT

func (h *DocumentHandler) UploadDocument(c *gin.Context) {
	workspaceID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid workspace ID",
		})
		return
	}

	userID, err := uuid.Parse(c.GetString("user_id"))
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Unauthenticated",
		})
		return
	}

	// Limit total multipart request body size.
	c.Request.Body = http.MaxBytesReader(
		c.Writer,
		c.Request.Body,
		MaxDocumentSize+(1<<20),
	)

	fileHeader, err := c.FormFile("file")
	if err != nil {
		status := http.StatusBadRequest
		message := "A valid file is required"

		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			status = http.StatusRequestEntityTooLarge
			message = "File size exceeds the upload limit"
		}

		c.JSON(status, gin.H{"error": message})
		return
	}

	if fileHeader.Size > MaxDocumentSize {
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{
			"error": "File size exceeds the 20 MB limit",
		})
		return
	}

	file, err := fileHeader.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to open uploaded file",
		})
		return
	}
	defer file.Close()

	request := UploadedDocumentRequest{
		WorkspaceID: workspaceID,
		Filename:    fileHeader.Filename,
		Size:        fileHeader.Size,
	}

	if err := request.Validate(); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	// Detect MIME type from actual file content.
	buffer := make([]byte, 512)
	n, readErr := file.Read(buffer)

	if readErr != nil && readErr != io.EOF {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Unable to read uploaded file",
		})
		return
	}

	request.MimeType = http.DetectContentType(buffer[:n])

	// Reset reader before uploading.
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Unable to process uploaded file",
		})
		return
	}

	document, err := h.Service.UploadDocument(
		c.Request.Context(),
		request,
		userID,
		file,
	)

	if err != nil {
		h.handleServiceError(c, err, "Failed to upload document")
		return
	}

	response.Data(
		c,
		http.StatusCreated,
		"Document uploaded successfully",
		gin.H{"document": document},
	)
}

// GET DOCUMENT DETAILS

func (h *DocumentHandler) GetDocument(c *gin.Context) {
	documentID, userID, ok := h.parseIDs(c)
	if !ok {
		return
	}

	document, err := h.Service.GetDocument(
		c.Request.Context(),
		documentID,
		userID,
	)

	if err != nil {
		h.handleServiceError(c, err, "Failed to retrieve document")
		return
	}

	response.Data(
		c,
		http.StatusOK,
		"Document fetched successfully",
		gin.H{"document": document},
	)
}

// DOWNLOAD DOCUMENT

func (h *DocumentHandler) DownloadDocument(c *gin.Context) {
	documentID, userID, ok := h.parseIDs(c)
	if !ok {
		return
	}

	document, file, err := h.Service.DownloadDocument(
		c.Request.Context(),
		documentID,
		userID,
	)

	if err != nil {
		h.handleServiceError(c, err, "Failed to download document")
		return
	}
	defer file.Close()

	c.Header("Content-Type", document.MimeType)
	c.Header("Content-Disposition", documentContentDisposition(document.Name))
	c.Header("Content-Length", strconv.FormatInt(document.Size, 10))

	c.Status(http.StatusOK)

	_, _ = io.Copy(c.Writer, file)
}

// DELETE DOCUMENT

func (h *DocumentHandler) DeleteDocument(c *gin.Context) {
	documentID, userID, ok := h.parseIDs(c)
	if !ok {
		return
	}

	err := h.Service.DeleteDocument(
		c.Request.Context(),
		documentID,
		userID,
	)

	if err != nil {
		h.handleServiceError(c, err, "Failed to delete document")
		return
	}

	response.Data(
		c,
		http.StatusOK,
		"Document deleted successfully",
		gin.H{},
	)
}

// COMMON HELPERS

func (h *DocumentHandler) parseIDs(
	c *gin.Context,
) (uuid.UUID, uuid.UUID, bool) {
	documentID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid document ID",
		})
		return uuid.Nil, uuid.Nil, false
	}

	userID, err := uuid.Parse(c.GetString("user_id"))
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Unauthenticated",
		})
		return uuid.Nil, uuid.Nil, false
	}

	return documentID, userID, true
}

func (h *DocumentHandler) handleServiceError(
	c *gin.Context,
	err error,
	defaultMessage string,
) {
	switch {
	case errors.Is(err, ErrWorkspaceAccessDenied),
		errors.Is(err, ErrDocumentAccessDenied),
		errors.Is(err, ErrInvalidDocumentRole):

		c.JSON(http.StatusForbidden, gin.H{
			"error": "You do not have permission to perform this action",
		})

	case errors.Is(err, ErrDocumentNotFound),
		errors.Is(err, gorm.ErrRecordNotFound):

		c.JSON(http.StatusNotFound, gin.H{
			"error": "Document not found",
		})

	case errors.Is(err, context.Canceled),
		errors.Is(err, context.DeadlineExceeded):

		c.JSON(http.StatusRequestTimeout, gin.H{
			"error": "Request timed out",
		})

	default:
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": defaultMessage,
		})
	}
}
