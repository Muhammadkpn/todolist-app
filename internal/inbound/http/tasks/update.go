package tasks

import (
	"base/internal/util"
	"base/pkg/constant"
	"context"
	"net/http"
	"strconv"
)

// Edit Task
// (PUT /tasks/{id})
func (c *Controller) EditTasksById(ctx context.Context, request EditTasksByIdRequestObject) (EditTasksByIdResponseObject, error) {
	span, ctx := util.UpdateCtxSpanController(ctx)
	defer span.End()

	claims, err := c.Jwt.GetClaims(ctx, request.Params.Authorization)
	if err != nil {
		return EditTasksById401JSONResponse{
			ErrorCode:    http.StatusUnauthorized,
			ErrorMessage: constant.MSG_UNAUTHORIZED,
		}, nil
	}

	// EditTask with priority and order support
	userId, _ := strconv.Atoi(claims.Id)
	taskId, _ := strconv.Atoi(request.Id)

	// Set default values if not provided
	priority := "MEDIUM"
	if request.Body.Priority != nil {
		priority = *request.Body.Priority
	}

	orderVal := 0
	if request.Body.Order != nil {
		orderVal = *request.Body.Order
	}

	err = c.Tasks.EditTask(ctx, userId, claims.Username, taskId, *request.Body.Title, *request.Body.Description, *request.Body.Status, priority, orderVal, request.Body.DueDate.Time, *request.Body.Labels)

	if err != nil {
		return EditTasksById400JSONResponse{
			ErrorCode:    http.StatusBadRequest,
			ErrorMessage: err.Error(),
		}, nil
	}

	return EditTasksById200JSONResponse{
		ErrorCode:    http.StatusOK,
		ErrorMessage: constant.MSG_GENERAL_SUCCESS,
	}, nil
}
