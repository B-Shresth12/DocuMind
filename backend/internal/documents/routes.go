package documents

import (
	"github.com/B-Shresth12/DocuMind/backend/internal/storage"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RegisterRoutes(
	api *gin.RouterGroup,
	db *gorm.DB,
	storageProvider storage.Storage,
	requireAuth gin.HandlerFunc,
) {
	documentService := &DocumentService{
		DB:      db,
		Storage: storageProvider,
	}

	documentHandler := &DocumentHandler{
		Service: documentService,
	}

	v1 := api.Group("/v1")
	v1.Use(requireAuth)

	workspacesRoutes := v1.Group("/workspaces")

	// Workspace document operations.
	workspacesRoutes.GET("/:id/documents", documentHandler.ListDocuments)

	workspacesRoutes.POST("/:id/documents", documentHandler.UploadDocument)

	// Individual document operations.
	documentsRoutes := v1.Group("/documents")

	documentsRoutes.GET("/:id", documentHandler.GetDocument)

	documentsRoutes.GET("/:id/download", documentHandler.DownloadDocument)

	documentsRoutes.DELETE("/:id", documentHandler.DeleteDocument)
}
