package model

import "time"

type Subtask struct {
	ID          int       `gorm:"column:id;primaryKey;not null"`
	TaskID      int       `gorm:"column:task_id;not null"`
	Title       string    `gorm:"column:title;not null"`
	IsCompleted bool      `gorm:"column:is_completed;default:false"`
	Order       int       `gorm:"column:order;default:0"`
	CreatedBy   string    `gorm:"column:created_by;not null"`
	CreatedDate time.Time `gorm:"column:created_date"`
	UpdatedBy   string    `gorm:"column:updated_by"`
	UpdatedDate time.Time `gorm:"column:updated_date"`

	// Foreign key relationship
	Task Task `gorm:"foreignKey:TaskID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
}

func (s *Subtask) TableName() string {
	return "subtask"
}
