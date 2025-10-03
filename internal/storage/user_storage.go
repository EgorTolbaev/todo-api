package storage

import (
	"database/sql"
	"errors"

	"github.com/egortolbaev/todo-api/internal/models"
)

// AddUser добавляет пользователя в базу
func AddUser(user models.User) (models.User, error) {
	query := `INSERT INTO users (username, password) VALUES ($1, $2) RETURNING id, created_at, updated_at`
	err := DB.QueryRow(query, user.Username, user.Password).Scan(&user.ID, &user.CreatedAt, &user.UpdatedAt)
	return user, err
}

// GetUserByUsername ищет пользователя по имени
func GetUserByUsername(username string) (models.User, error) {
	var user models.User
	query := `SELECT id, username, password, created_at, updated_at FROM users WHERE username=$1`
	err := DB.QueryRow(query, username).Scan(&user.ID, &user.Username, &user.Password, &user.CreatedAt, &user.UpdatedAt)
	if err == sql.ErrNoRows {
		return user, errors.New("user not found")
	}
	return user, err
}
