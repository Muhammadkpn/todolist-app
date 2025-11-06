package impl

import (
	dbModel "base/internal/repository/db/model"
	"base/internal/util"
	"context"
	"time"
)

// UpdateSubtask updates an existing subtask
func (u *usecase) UpdateSubtask(ctx context.Context, id int, username string, title string, isCompleted bool, orderVal int) (err error) {
	span, ctx := util.UpdateCtxSpanUsecase(ctx)
	defer span.End()

	subtask := dbModel.Subtask{
		ID:          id,
		Title:       title,
		IsCompleted: isCompleted,
		Order:       orderVal,
		UpdatedBy:   username,
		UpdatedDate: time.Now(),
	}

	err = u.Subtask.UpdateSubtask(ctx, subtask)
	if err != nil {
		return err
	}

	return nil
}
