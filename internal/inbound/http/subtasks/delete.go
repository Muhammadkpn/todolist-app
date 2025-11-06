package subtasks

import (
	"base/internal/util"
	"base/pkg/constant"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
)

// DeleteSubtask handles DELETE /subtasks/{id}
func (c *Controller) DeleteSubtask(ctx echo.Context) error {
	span, _ := util.UpdateCtxSpanController(ctx.Request().Context())
	defer span.End()

	// Get JWT claims
	authHeader := ctx.Request().Header.Get("Authorization")
	_, err := c.Jwt.GetClaims(ctx.Request().Context(), authHeader)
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

	// Delete subtask
	err = c.Subtasks.DeleteSubtask(ctx.Request().Context(), subtaskID)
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
