package subtask

import (
	"context"
)

type Usecase interface {
	GetSubtasksByTaskID(ctx context.Context, taskID int) (subtasks []SubtaskResponse, err error)
	GetSubtaskByID(ctx context.Context, id int) (subtask SubtaskResponse, err error)
	CreateSubtask(ctx context.Context, taskID int, username string, title string, orderVal int) (err error)
	UpdateSubtask(ctx context.Context, id int, username string, title string, isCompleted bool, orderVal int) (err error)
	DeleteSubtask(ctx context.Context, id int) (err error)
	BulkCreateSubtasks(ctx context.Context, taskID int, username string, subtasks []SubtaskInput) (err error)
}

// SubtaskInput represents the input for creating/updating subtasks
type SubtaskInput struct {
	Title string
	Order int
}

// SubtaskResponse represents the output for subtask queries
type SubtaskResponse struct {
	ID          int
	TaskID      int
	Title       string
	IsCompleted bool
	Order       int
}
