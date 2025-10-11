package http

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/hinha/go-scheduler/internal/domain"
	"github.com/hinha/go-scheduler/internal/usecase"
	"github.com/labstack/echo/v4"
)

// ScheduleHandler handles HTTP requests for schedule operations
type ScheduleHandler struct {
	createUsecase *usecase.CreateScheduleUsecase
	updateUsecase *usecase.UpdateScheduleUsecase
	pauseUsecase  *usecase.PauseScheduleUsecase
	resumeUsecase *usecase.ResumeScheduleUsecase
	runNowUsecase *usecase.RunNowScheduleUsecase
	listUsecase   *usecase.ListSchedulesUsecase
}

// NewScheduleHandler creates a new ScheduleHandler
func NewScheduleHandler(
	createUsecase *usecase.CreateScheduleUsecase,
	updateUsecase *usecase.UpdateScheduleUsecase,
	pauseUsecase *usecase.PauseScheduleUsecase,
	resumeUsecase *usecase.ResumeScheduleUsecase,
	runNowUsecase *usecase.RunNowScheduleUsecase,
	listUsecase *usecase.ListSchedulesUsecase,
) *ScheduleHandler {
	return &ScheduleHandler{
		createUsecase: createUsecase,
		updateUsecase: updateUsecase,
		pauseUsecase:  pauseUsecase,
		resumeUsecase: resumeUsecase,
		runNowUsecase: runNowUsecase,
		listUsecase:   listUsecase,
	}
}

// CreateSchedule handles creating a new schedule
// @Summary Create a new schedule
// @Description Create a new scheduled task with cron expression
// @Tags schedules
// @Accept json
// @Produce json
// @Param schedule body CreateScheduleRequest true "Schedule details"
// @Success 201 {object} ScheduleResponse
// @Failure 400 {object} ErrorResponse
// @Router /v1/schedules [post]
func (h *ScheduleHandler) CreateSchedule(c echo.Context) error {
	var req domain.Schedule
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": fmt.Sprintf("Invalid request body, %v", err),
		})
	}

	ctx := c.Request().Context()
	if err := h.createUsecase.Execute(ctx, &req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
	}

	return c.JSON(http.StatusCreated, req)
}

// UpdateSchedule handles updating an existing schedule
// @Summary Update an existing schedule
// @Description Update a scheduled task by ID
// @Tags schedules
// @Accept json
// @Produce json
// @Param id path int true "Schedule ID"
// @Param schedule body UpdateScheduleRequest true "Updated schedule details"
// @Success 200 {object} ScheduleResponse
// @Failure 400 {object} ErrorResponse
// @Router /v1/schedules/{id} [put]
func (h *ScheduleHandler) UpdateSchedule(c echo.Context) error {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid schedule ID",
		})
	}

	var req domain.Schedule
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid request body",
		})
	}

	// Set the ID from the URL parameter
	req.ID = id

	ctx := c.Request().Context()
	if err := h.updateUsecase.Execute(ctx, &req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, req)
}

// PauseSchedule handles pausing a schedule
// @Summary Pause a schedule
// @Description Pause a scheduled task by ID
// @Tags schedules
// @Produce json
// @Param id path int true "Schedule ID"
// @Success 200 {object} MessageResponse
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /v1/schedules/{id}:pause [post]
func (h *ScheduleHandler) PauseSchedule(c echo.Context) error {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid schedule ID",
		})
	}

	ctx := c.Request().Context()
	if err := h.pauseUsecase.Execute(ctx, id); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]string{
		"message": "Schedule paused successfully",
	})
}

// ResumeSchedule handles resuming a schedule
// @Summary Resume a paused schedule
// @Description Resume a paused scheduled task by ID
// @Tags schedules
// @Produce json
// @Param id path int true "Schedule ID"
// @Success 200 {object} MessageResponse
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /v1/schedules/{id}:resume [post]
func (h *ScheduleHandler) ResumeSchedule(c echo.Context) error {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid schedule ID",
		})
	}

	ctx := c.Request().Context()
	if err := h.resumeUsecase.Execute(ctx, id); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]string{
		"message": "Schedule resumed successfully",
	})
}

// RunNowSchedule handles running a schedule immediately
// @Summary Run a schedule immediately
// @Description Execute a scheduled task immediately, bypassing the cron schedule
// @Tags schedules
// @Produce json
// @Param id path int true "Schedule ID"
// @Success 200 {object} MessageResponse
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /v1/schedules/{id}:runNow [post]
func (h *ScheduleHandler) RunNowSchedule(c echo.Context) error {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid schedule ID",
		})
	}

	ctx := c.Request().Context()
	if err := h.runNowUsecase.Execute(ctx, id); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]string{
		"message": "Schedule executed immediately",
	})
}

// ListSchedules handles listing schedules with filters
// @Summary List schedules
// @Description List all schedules with optional filtering by tenant, status, and tags
// @Tags schedules
// @Produce json
// @Param tenant query string false "Filter by tenant"
// @Param status query string false "Filter by status (ACTIVE or PAUSED)"
// @Param tags query string false "Filter by tags (comma-separated)"
// @Param limit query int false "Number of results to return" default(10)
// @Param offset query int false "Offset for pagination" default(0)
// @Success 200 {object} ListSchedulesResponse
// @Failure 500 {object} ErrorResponse
// @Router /v1/schedules [get]
func (h *ScheduleHandler) ListSchedules(c echo.Context) error {
	tenant := c.QueryParam("tenant")
	status := c.QueryParam("status")
	tagsParam := c.QueryParam("tags")

	var tags []string
	if tagsParam != "" {
		tags = strings.Split(tagsParam, ",")
	}

	limit, _ := strconv.Atoi(c.QueryParam("limit"))
	if limit == 0 {
		limit = 10
	}

	offset, _ := strconv.Atoi(c.QueryParam("offset"))
	if offset < 0 {
		offset = 0
	}

	ctx := c.Request().Context()
	schedules, err := h.listUsecase.Execute(ctx, tenant, status, tags, limit, offset)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"schedules": schedules,
		"limit":     limit,
		"offset":    offset,
	})
}
