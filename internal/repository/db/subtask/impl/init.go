package impl

import (
	subtaskRepository "base/internal/repository/db/subtask"
	pkgConfig "base/pkg/config"

	"gorm.io/gorm"
)

type repository struct {
	DbGorm *gorm.DB
	Config pkgConfig.Config
}

func New(dbGorm *gorm.DB, cfg pkgConfig.Config) subtaskRepository.Repository {
	return &repository{
		DbGorm: dbGorm,
		Config: cfg,
	}
}
