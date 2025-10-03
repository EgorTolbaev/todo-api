package models

import "time"

// User представляет пользователя системы
type User struct {
	ID        int       `json:"id"`         // Уникальный ID пользователя
	Username  string    `json:"username"`   // Логин пользователя
	Password  string    `json:"password"`   // Хешированный пароль
	CreatedAt time.Time `json:"created_at"` // Время создания
	UpdatedAt time.Time `json:"updated_at"` // Время последнего обновления
}
