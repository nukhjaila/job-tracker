package handler

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"job-tracker/internal/model"
	"job-tracker/internal/storage"

	"github.com/gin-gonic/gin"
)

type ApplicationHandler struct {
	storage *storage.Storage
}

func NewApplicationHandler(st *storage.Storage) *ApplicationHandler {
	return &ApplicationHandler{storage: st}
}

func validStatus(s string) bool {
	switch s {
	case model.StatusWishlist, model.StatusApplied, model.StatusInterview,
		model.StatusRejected, model.StatusOffer:
		return true
	}
	return false
}

func parseID(c *gin.Context) (int, bool) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.String(http.StatusBadRequest, "Invalid application ID")
		return 0, false
	}
	return id, true
}

func bindJSON(c *gin.Context, dst any) bool {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1<<20)
	if err := c.ShouldBindJSON(dst); err != nil {
		c.String(http.StatusBadRequest, "Invalid JSON body")
		return false
	}
	return true
}

func (h *ApplicationHandler) GetApplications(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	applications, err := h.storage.GetApplications(ctx)
	if err != nil {
		log.Printf("get applications: %v", err)
		c.String(http.StatusInternalServerError, "Failed to load applications")
		return
	}
	c.JSON(http.StatusOK, applications)
}

func (h *ApplicationHandler) CreateApplication(c *gin.Context) {
	var app model.Application
	if !bindJSON(c, &app) {
		return
	}

	app.Company = strings.TrimSpace(app.Company)
	app.Position = strings.TrimSpace(app.Position)
	if app.Company == "" || app.Position == "" {
		c.String(http.StatusBadRequest, "Company and position are required")
		return
	}
	if app.Status == "" {
		app.Status = model.StatusWishlist
	}
	if !validStatus(app.Status) {
		c.String(http.StatusBadRequest, "Invalid status")
		return
	}
	if app.PositionInColumn < 0 {
		c.String(http.StatusBadRequest, "Position in column must not be negative")
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	if err := h.storage.CreateApplication(ctx, &app); err != nil {
		log.Printf("create application: %v", err)
		c.String(http.StatusInternalServerError, "Failed to create application")
		return
	}
	c.JSON(http.StatusCreated, app)
}

func (h *ApplicationHandler) DeleteApplication(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	if err := h.storage.DeleteApplication(ctx, id); err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			c.String(http.StatusNotFound, "Application not found")
			return
		}
		log.Printf("delete application: %v", err)
		c.String(http.StatusInternalServerError, "Failed to delete application")
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *ApplicationHandler) UpdateApplicationStatus(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	var input struct {
		Status string `json:"status"`
	}
	if !bindJSON(c, &input) {
		return
	}
	if !validStatus(input.Status) {
		c.String(http.StatusBadRequest, "Invalid status")
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	if err := h.storage.UpdateApplicationStatus(ctx, id, input.Status); err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			c.String(http.StatusNotFound, "Application not found")
			return
		}
		log.Printf("update application status: %v", err)
		c.String(http.StatusInternalServerError, "Failed to update application status")
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *ApplicationHandler) UpdateApplication(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	var input struct {
		Company          string     `json:"company"`
		Position         string     `json:"position"`
		URL              string     `json:"url"`
		Status           string     `json:"status"`
		InterviewDate    *time.Time `json:"interview_date"`
		Notes            string     `json:"notes"`
		PositionInColumn int        `json:"position_in_column"`
	}
	if !bindJSON(c, &input) {
		return
	}

	input.Company = strings.TrimSpace(input.Company)
	input.Position = strings.TrimSpace(input.Position)
	if input.Company == "" || input.Position == "" {
		c.String(http.StatusBadRequest, "Company and position are required")
		return
	}
	if !validStatus(input.Status) {
		c.String(http.StatusBadRequest, "Invalid status")
		return
	}
	if input.PositionInColumn < 0 {
		c.String(http.StatusBadRequest, "Position in column must not be negative")
		return
	}

	app := model.Application{
		ID:               id,
		Company:          input.Company,
		Position:         input.Position,
		URL:              input.URL,
		Status:           input.Status,
		InterviewDate:    input.InterviewDate,
		Notes:            input.Notes,
		PositionInColumn: input.PositionInColumn,
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	if err := h.storage.UpdateApplication(ctx, &app); err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			c.String(http.StatusNotFound, "Application not found")
			return
		}
		log.Printf("update application: %v", err)
		c.String(http.StatusInternalServerError, "Failed to update application")
		return
	}
	c.JSON(http.StatusOK, app)
}
