package jobs

import (
	"errors"
	"net/http"

	"github.com/B-Shresth12/DocuMind/backend/response"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type JobHandler struct {
	Service *JobService
}

// POST /documents/:id/process

func (h *JobHandler) ProcessDocument(c *gin.Context) {
	documentID, userID, ok := h.parseIDs(c, "id")
	if !ok {
		return
	}

	job, err := h.Service.CreateDocumentJob(
		c.Request.Context(),
		documentID,
		userID,
	)
	if err != nil {
		h.handleError(c, err, "Failed to queue document processing")
		return
	}

	response.Data(
		c,
		http.StatusAccepted,
		"Document processing queued successfully",
		gin.H{"job": job},
	)
}

// GET /documents/:id/jobs

func (h *JobHandler) ListDocumentJobs(c *gin.Context) {
	documentID, userID, ok := h.parseIDs(c, "id")
	if !ok {
		return
	}

	jobs, err := h.Service.DocumentJobs(
		c.Request.Context(),
		documentID,
		userID,
	)
	if err != nil {
		h.handleError(c, err, "Failed to retrieve document jobs")
		return
	}

	response.Data(
		c,
		http.StatusOK,
		"Document jobs fetched successfully",
		gin.H{"jobs": jobs},
	)
}

// GET /jobs/:id

func (h *JobHandler) GetJob(c *gin.Context) {
	jobID, userID, ok := h.parseIDs(c, "id")
	if !ok {
		return
	}

	job, err := h.Service.GetJob(
		c.Request.Context(),
		jobID,
		userID,
	)
	if err != nil {
		h.handleError(c, err, "Failed to retrieve job")
		return
	}

	response.Data(
		c,
		http.StatusOK,
		"Job fetched successfully",
		gin.H{"job": job},
	)
}

// POST /jobs/:id/retry

func (h *JobHandler) RetryJob(c *gin.Context) {
	jobID, userID, ok := h.parseIDs(c, "id")
	if !ok {
		return
	}

	job, err := h.Service.RetryJob(
		c.Request.Context(),
		jobID,
		userID,
	)
	if err != nil {
		h.handleError(c, err, "Failed to retry job")
		return
	}

	response.Data(
		c,
		http.StatusAccepted,
		"Job queued for retry successfully",
		gin.H{"job": job},
	)
}

// COMMON HELPERS

func (h *JobHandler) parseIDs(
	c *gin.Context,
	param string,
) (uuid.UUID, uuid.UUID, bool) {
	resourceID, err := uuid.Parse(c.Param(param))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid ID",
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

	return resourceID, userID, true
}

func (h *JobHandler) handleError(
	c *gin.Context,
	err error,
	defaultMessage string,
) {
	switch {
	case errors.Is(err, ErrWorkspaceDenied),
		errors.Is(err, ErrInvalidJobRole):

		c.JSON(http.StatusForbidden, gin.H{
			"error": "You do not have permission to perform this action",
		})

	case errors.Is(err, ErrDocumentNotFound),
		errors.Is(err, ErrJobNotFound),
		errors.Is(err, gorm.ErrRecordNotFound):

		c.JSON(http.StatusNotFound, gin.H{
			"error": "Document or job not found",
		})

	case errors.Is(err, ErrActiveJobExists),
		errors.Is(err, ErrJobNotRetryable),
		errors.Is(err, ErrMaxRetriesReached):

		c.JSON(http.StatusConflict, gin.H{
			"error": err.Error(),
		})

	default:
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": defaultMessage,
		})
	}
}
