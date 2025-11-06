package subtask

import (
	"base/internal/repository/db/model"
	"context"
)

type Repository interface {
	GetSubtasksByTaskID(ctx context.Context, taskID int) (subtasks []model.Subtask, err error)
	GetSubtaskByID(ctx context.Context, id int) (subtask model.Subtask, err error)
	CreateSubtask(ctx context.Context, request model.Subtask) (err error)
	UpdateSubtask(ctx context.Context, request model.Subtask) (err error)
	DeleteSubtask(ctx context.Context, id int) (err error)
	BulkCreateSubtasks(ctx context.Context, subtasks []model.Subtask) (err error)
}
