package impl

import (
	"base/internal/util"
	"base/internal/usecases/subtask"
	"context"
)

// GetSubtasksByTaskID retrieves all subtasks for a specific task
func (u *usecase) GetSubtasksByTaskID(ctx context.Context, taskID int) (subtasks []subtask.SubtaskResponse, err error) {
	span, ctx := util.UpdateCtxSpanUsecase(ctx)
	defer span.End()

	dbSubtasks, err := u.Subtask.GetSubtasksByTaskID(ctx, taskID)
	if err != nil {
		return nil, err
	}

	// Convert DB models to response models
	for _, st := range dbSubtasks {
		subtasks = append(subtasks, subtask.SubtaskResponse{
			ID:          st.ID,
			TaskID:      st.TaskID,
			Title:       st.Title,
			IsCompleted: st.IsCompleted,
			Order:       st.Order,
		})
	}

	return subtasks, nil
}

// GetSubtaskByID retrieves a single subtask by ID
func (u *usecase) GetSubtaskByID(ctx context.Context, id int) (response subtask.SubtaskResponse, err error) {
	span, ctx := util.UpdateCtxSpanUsecase(ctx)
	defer span.End()

	dbSubtask, err := u.Subtask.GetSubtaskByID(ctx, id)
	if err != nil {
		return response, err
	}

	response = subtask.SubtaskResponse{
		ID:          dbSubtask.ID,
		TaskID:      dbSubtask.TaskID,
		Title:       dbSubtask.Title,
		IsCompleted: dbSubtask.IsCompleted,
		Order:       dbSubtask.Order,
	}

	return response, nil
}
