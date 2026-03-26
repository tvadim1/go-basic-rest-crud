package models

import "time"

type Task struct {
	ID          int       `db:"id" json:"id"`
	Title       string    `db:"title" json:"title"`
	Description string    `db:"description" json:"description"`
	Completed   bool      `db:"completed" json:"completed"`
	CreatedAt   time.Time `db:"created_at" json:"created_at"`
	UpdatedAt   time.Time `db:"updated_at" json:"updated_at"`
}

type CreateTaskDto struct {
	Title       string `json:"title" validate:"required"` // пакет валидатор не подключал
	Description string `json:"description" validate:"required"`
	Completed   bool   `json:"completed"`
}

type UpdateTaskDto struct {
	Title       *string `json:"title,omitempty"` //если поле пусто, не добавляй его в итоговый JSON
	Description *string `json:"description,omitempty"`
	Completed   *bool   `json:"completed,omitempty"`
}
