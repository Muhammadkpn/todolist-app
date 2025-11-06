package tasks

import (
	"base/internal/util"
	"base/pkg/constant"
	"context"
	"net/http"
	"strconv"
)

// Create New Task
// (POST /tasks)
func (c *Controller) CreateTask(ctx context.Context, request CreateTaskRequestObject) (CreateTaskResponseObject, error) {
	span, ctx := util.UpdateCtxSpanController(ctx)
	defer span.End()

	claims, err := c.Jwt.GetClaims(ctx, request.Params.Authorization)
	if err != nil {
		return CreateTask401JSONResponse{
			ErrorCode:    http.StatusUnauthorized,
			ErrorMessage: constant.MSG_UNAUTHORIZED,
		}, nil
	}

	// CreateTask with priority and order support
	userId, _ := strconv.Atoi(claims.Id)

	// Set default values if not provided
	priority := "MEDIUM"
	if request.Body.Priority != nil {
		priority = *request.Body.Priority
	}

	orderVal := 0
	if request.Body.Order != nil {
		orderVal = *request.Body.Order
	}

	err = c.Tasks.CreateTask(ctx, userId, claims.Username, request.Body.Title, request.Body.Description, request.Body.Status, priority, orderVal, request.Body.DueDate.Time, *request.Body.Labels)

	if err != nil {
		return CreateTask400JSONResponse{
			ErrorCode:    http.StatusBadRequest,
			ErrorMessage: err.Error(),
		}, nil
	}

	return CreateTask200JSONResponse{
		ErrorCode:    http.StatusOK,
		ErrorMessage: constant.MSG_GENERAL_SUCCESS,
	}, nil
}
