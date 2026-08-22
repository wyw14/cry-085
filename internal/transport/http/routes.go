package httptransport

import (
	"github.com/gin-gonic/gin"
	"github.com/wyw14/cry-085/internal/middleware"
)

func NewRouter(h *Handler) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery(), middleware.RequestID(), middleware.SecurityHeaders())
	r.GET("/healthz", h.Health)
	r.GET("/readyz", h.Ready)
	api := r.Group("/api/v1")
	api.GET("/repositories", h.ListRepositories)
	api.POST("/branches", h.CreateBranch)
	api.POST("/merge-requests", h.OpenMerge)
	api.POST("/merge-requests/:id/reviews", h.Review)
	api.POST("/merge-requests/:id/checks", h.Check)
	api.POST("/merge-requests/:id/merge", h.Merge)
	api.GET("/reports/:repository", h.Report)
	return r
}
