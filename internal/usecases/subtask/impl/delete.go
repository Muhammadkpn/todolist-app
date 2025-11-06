package impl

import (
	"base/internal/util"
	"context"
)

// DeleteSubtask deletes a subtask
func (u *usecase) DeleteSubtask(ctx context.Context, id int) (err error) {
	span, ctx := util.UpdateCtxSpanUsecase(ctx)
	defer span.End()

	err = u.Subtask.DeleteSubtask(ctx, id)
	if err != nil {
		return err
	}

	return nil
}
