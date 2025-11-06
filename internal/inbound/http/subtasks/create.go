package subtasks

import (
	"base/internal/util"
	"base/pkg/constant"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
)

type CreateSubtaskRequest struct {
	TaskID int    `json:"task_id"`
	Title  string `json:"title"`
	Order  int    `json:"order"`
}

// CreateSubtask handles POST /subtasks
func (c *Controller) CreateSubtask(ctx echo.Context) error {
	span, _ := util.UpdateCtxSpanController(ctx.Request().Context())
	defer span.End()

	// Get JWT claims
	authHeader := ctx.Request().Header.Get("Authorization")
	claims, err := c.Jwt.GetClaims(ctx.Request().Context(), authHeader)
	if err != nil {
		return ctx.JSON(http.StatusUnauthorized, map[string]interface{}{
			"error_code":    http.StatusUnauthorized,
			"error_message": constant.MSG_UNAUTHORIZED,
		})
	}

	// Parse request body
	var req CreateSubtaskRequest
	if err := json.NewDecoder(ctx.Request().Body).Decode(&req); err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]interface{}{
			"error_code":    http.StatusBadRequest,
			"error_message": "Invalid request body",
		})
	}

	// Create subtask
	err = c.Subtasks.CreateSubtask(ctx.Request().Context(), req.TaskID, claims.Username, req.Title, req.Order)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]interface{}{
			"error_code":    http.StatusBadRequest,
			"error_message": err.Error(),
		})
	}

	return ctx.JSON(http.StatusOK, map[string]interface{}{
		"error_code":    http.StatusOK,
		"error_message": constant.MSG_GENERAL_SUCCESS,
	})
}

// GetSubtasksByTaskID handles GET /tasks/{taskId}/subtasks
func (c *Controller) GetSubtasksByTaskID(ctx echo.Context) error {
	span, _ := util.UpdateCtxSpanController(ctx.Request().Context())
	defer span.End()

	// Get JWT claims for authentication
	authHeader := ctx.Request().Header.Get("Authorization")
	_, err := c.Jwt.GetClaims(ctx.Request().Context(), authHeader)
	if err != nil {
		return ctx.JSON(http.StatusUnauthorized, map[string]interface{}{
			"error_code":    http.StatusUnauthorized,
			"error_message": constant.MSG_UNAUTHORIZED,
		})
	}

	// Get task ID from URL parameter
	taskID, err := strconv.Atoi(ctx.Param("taskId"))
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]interface{}{
			"error_code":    http.StatusBadRequest,
			"error_message": "Invalid task ID",
		})
	}

	// Get subtasks
	subtasks, err := c.Subtasks.GetSubtasksByTaskID(ctx.Request().Context(), taskID)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]interface{}{
			"error_code":    http.StatusBadRequest,
			"error_message": err.Error(),
		})
	}

	return ctx.JSON(http.StatusOK, map[string]interface{}{
		"error_code":    http.StatusOK,
		"error_message": constant.MSG_GENERAL_SUCCESS,
		"data":          subtasks,
	})
}
