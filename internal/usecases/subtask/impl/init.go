package impl

import (
	"base/internal/repository/db/subtask"
	subtaskUsecase "base/internal/usecases/subtask"
)

type usecase struct {
	Subtask subtask.Repository
}

func New(subtaskRepository subtask.Repository) subtaskUsecase.Usecase {
	return &usecase{
		Subtask: subtaskRepository,
	}
}
