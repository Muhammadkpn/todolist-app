package subtasks

import (
	jwtUsecase "base/internal/usecases/jwt"
	"base/internal/usecases/subtask"

	"go.uber.org/dig"
)

type Controller struct {
	dig.In
	Jwt      jwtUsecase.Usecase
	Subtasks subtask.Usecase
}
