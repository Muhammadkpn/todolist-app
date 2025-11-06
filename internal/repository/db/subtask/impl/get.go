package impl

import (
	"base/internal/repository/db/model"
	"base/internal/util"
	"context"

	"gorm.io/gorm"
)

// GetSubtasksByTaskID retrieves all subtasks for a given task ID
func (r *repository) GetSubtasksByTaskID(ctx context.Context, taskID int) (subtasks []model.Subtask, err error) {
	span, ctx := util.UpdateCtxSpanRepository(ctx)
	defer span.End()

	db := r.DbGorm.WithContext(ctx).Model(&model.Subtask{})

	// Query subtasks by task ID, ordered by order field
	result := db.Where("task_id = ?", taskID).Order("\"order\" ASC").Find(&subtasks)
	err = util.HandleError(result)

	return
}

// GetSubtaskByID retrieves a single subtask by its ID
func (r *repository) GetSubtaskByID(ctx context.Context, id int) (subtask model.Subtask, err error) {
	span, ctx := util.UpdateCtxSpanRepository(ctx)
	defer span.End()

	result := r.DbGorm.WithContext(ctx).First(&subtask, id)

	if err = result.Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return subtask, err
		}
		return subtask, err
	}

	return subtask, nil
}
