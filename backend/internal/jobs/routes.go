package jobs

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RegisterRoutes(
	api *gin.RouterGroup,
	db *gorm.DB,
	requireAuth gin.HandlerFunc,
) {
	jobService := &JobService{
		DB: db,
	}

	jobHandler := &JobHandler{
		Service: jobService,
	}

	v1 := api.Group("/v1")
	v1.Use(requireAuth)

	// Document processing operations.
	documentsRoutes := v1.Group("/documents")

	documentsRoutes.POST("/:id/process", jobHandler.ProcessDocument)
	documentsRoutes.GET("/:id/jobs", jobHandler.ListDocumentJobs)

	// Individual job operations.
	jobsRoutes := v1.Group("/jobs")

	jobsRoutes.GET("/:id", jobHandler.GetJob)
	jobsRoutes.POST("/:id/retry", jobHandler.RetryJob)
}
