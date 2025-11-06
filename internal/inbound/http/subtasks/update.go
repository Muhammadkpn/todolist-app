package subtasks

import (
	"base/internal/util"
	"base/pkg/constant"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
)

type UpdateSubtaskRequest struct {
	Title       string `json:"title"`
	IsCompleted bool   `json:"is_completed"`
	Order       int    `json:"order"`
}

// UpdateSubtask handles PUT /subtasks/{id}
func (c *Controller) UpdateSubtask(ctx echo.Context) error {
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

	// Get subtask ID from URL parameter
	subtaskID, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]interface{}{
			"error_code":    http.StatusBadRequest,
			"error_message": "Invalid subtask ID",
		})
	}

	// Parse request body
	var req UpdateSubtaskRequest
	if err := json.NewDecoder(ctx.Request().Body).Decode(&req); err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]interface{}{
			"error_code":    http.StatusBadRequest,
			"error_message": "Invalid request body",
		})
	}

	// Update subtask
	err = c.Subtasks.UpdateSubtask(ctx.Request().Context(), subtaskID, claims.Username, req.Title, req.IsCompleted, req.Order)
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
