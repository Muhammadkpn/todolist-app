package impl

import (
	dbModel "base/internal/repository/db/model"
	"base/internal/util"
	"context"
	"time"
)

// CreateSubtask creates a new subtask
func (u *usecase) CreateSubtask(ctx context.Context, taskID int, username string, title string, orderVal int) (err error) {
	span, ctx := util.UpdateCtxSpanUsecase(ctx)
	defer span.End()

	subtask := dbModel.Subtask{
		TaskID:      taskID,
		Title:       title,
		IsCompleted: false,
		Order:       orderVal,
		CreatedBy:   username,
		CreatedDate: time.Now(),
		UpdatedBy:   username,
		UpdatedDate: time.Now(),
	}

	err = u.Subtask.CreateSubtask(ctx, subtask)
	if err != nil {
		return err
	}

	return nil
}

// BulkCreateSubtasks creates multiple subtasks in one go
func (u *usecase) BulkCreateSubtasks(ctx context.Context, taskID int, username string, inputs []struct {
	Title string
	Order int
}) (err error) {
	span, ctx := util.UpdateCtxSpanUsecase(ctx)
	defer span.End()

	var subtasks []dbModel.Subtask
	for _, input := range inputs {
		subtask := dbModel.Subtask{
			TaskID:      taskID,
			Title:       input.Title,
			IsCompleted: false,
			Order:       input.Order,
			CreatedBy:   username,
			CreatedDate: time.Now(),
			UpdatedBy:   username,
			UpdatedDate: time.Now(),
		}
		subtasks = append(subtasks, subtask)
	}

	err = u.Subtask.BulkCreateSubtasks(ctx, subtasks)
	if err != nil {
		return err
	}

	return nil
}
