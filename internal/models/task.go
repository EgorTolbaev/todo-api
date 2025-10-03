package models

import (
	"time"
)

// Task представляет задачу с основными полями
type Task struct {
	ID          int       `json:"id"`          // Уникальный идентификатор задачи
	UserID      int       `json:"user_id"`     // ID владельца задачи
	Title       string    `json:"title"`       // Заголовок задачи
	Description string    `json:"description"` // Описание задачи
	Status      string    `json:"status"`      // Статус (например, "created", "done")
	CreatedAt   time.Time `json:"created_at"`  // Время создания
	UpdatedAt   time.Time `json:"updated_at"`  // Время последнего обновления
}
