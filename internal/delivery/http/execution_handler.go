package http

import (
	"net/http"
	"strconv"

	"github.com/hinha/go-scheduler/internal/usecase"
	"github.com/labstack/echo/v4"
)

// ExecutionHandler handles HTTP requests for execution operations
type ExecutionHandler struct {
	listUsecase *usecase.ListExecutionsUsecase
}

// NewExecutionHandler creates a new ExecutionHandler
func NewExecutionHandler(listUsecase *usecase.ListExecutionsUsecase) *ExecutionHandler {
	return &ExecutionHandler{
		listUsecase: listUsecase,
	}
}

// ListExecutions handles listing executions for a schedule
func (h *ExecutionHandler) ListExecutions(c echo.Context) error {
	scheduleID, err := strconv.ParseInt(c.Param("schedule_id"), 10, 64)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid schedule ID",
		})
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
	executions, err := h.listUsecase.Execute(ctx, scheduleID, limit, offset)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"executions": executions,
		"limit":      limit,
		"offset":     offset,
	})
}
