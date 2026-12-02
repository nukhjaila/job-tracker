package handler

import (
	"net/http"

	"job-tracker/internal/cache"
	"job-tracker/internal/storage"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

func NewRouter(st *storage.Storage, rc *cache.Cache) *gin.Engine {
	binding.EnableDecoderDisallowUnknownFields = true

	r := gin.Default()

	h := NewApplicationHandler(st, rc)
	api := r.Group("/api/applications")
	{
		api.GET("", h.GetApplications)
		api.POST("", h.CreateApplication)
		api.PUT("/:id", h.UpdateApplication)
		api.PATCH("/:id/status", h.UpdateApplicationStatus)
		api.DELETE("/:id", h.DeleteApplication)
	}

	r.GET("/api/reminders", h.GetReminders)

	r.NoRoute(gin.WrapH(http.FileServer(http.Dir("web"))))

	return r
}
