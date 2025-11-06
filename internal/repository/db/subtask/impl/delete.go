package impl

import (
	"base/internal/repository/db/model"
	"base/internal/util"
	"context"
)

// DeleteSubtask deletes a subtask from the database
func (r *repository) DeleteSubtask(ctx context.Context, id int) (err error) {
	span, ctx := util.UpdateCtxSpanRepository(ctx)
	defer span.End()

	db := r.DbGorm.WithContext(ctx)

	result := db.Delete(&model.Subtask{}, id)
	err = util.HandleError(result)

	return
}
