package impl

import (
	"base/internal/repository/db/model"
	"base/internal/util"
	"context"
)

// CreateSubtask creates a new subtask in the database
func (r *repository) CreateSubtask(ctx context.Context, request model.Subtask) (err error) {
	span, ctx := util.UpdateCtxSpanRepository(ctx)
	defer span.End()

	db := r.DbGorm.WithContext(ctx)

	result := db.Model(&model.Subtask{}).Create(&request)

	err = util.HandleError(result)

	return
}

// BulkCreateSubtasks creates multiple subtasks in a single transaction
func (r *repository) BulkCreateSubtasks(ctx context.Context, subtasks []model.Subtask) (err error) {
	span, ctx := util.UpdateCtxSpanRepository(ctx)
	defer span.End()

	db := r.DbGorm.WithContext(ctx)

	result := db.Model(&model.Subtask{}).Create(&subtasks)

	err = util.HandleError(result)

	return
}
