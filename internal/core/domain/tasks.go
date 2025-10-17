package domain

import (
	"database/sql"
	"time"
)

type Task struct {
	ID          uint         `gorm:"primarykey" json:"id"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
	DeletedAt   sql.NullTime `gorm:"index" json:"-"`
	Assignee    string       `gorm:"type:varchar(200)"`
	Title       string       `gorm:"type:varchar(200)"`
	Description string       `gorm:"type:text"`
	Status      string       `gorm:"type:varchar(20);default:'pending'"` // e.g., pending, done
}
