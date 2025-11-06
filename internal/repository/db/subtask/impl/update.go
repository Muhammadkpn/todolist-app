package impl

import (
	"base/internal/repository/db/model"
	"base/internal/util"
	"context"
	"time"
)

// UpdateSubtask updates an existing subtask
func (r *repository) UpdateSubtask(ctx context.Context, request model.Subtask) (err error) {
	span, ctx := util.UpdateCtxSpanRepository(ctx)
	defer span.End()

	db := r.DbGorm.WithContext(ctx)

	req := model.Subtask{
		Title:       request.Title,
		IsCompleted: request.IsCompleted,
		Order:       request.Order,
		UpdatedBy:   request.UpdatedBy,
		UpdatedDate: time.Now(),
	}

	result := db.Model(&model.Subtask{}).Where("\"id\" = ?", request.ID).Updates(&req)
	err = util.HandleError(result)

	return
}
