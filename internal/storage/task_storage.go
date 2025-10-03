package storage

import (
	"database/sql"
	"errors"

	"github.com/egortolbaev/todo-api/internal/models"
)

// AddTask добавляет задачу
func AddTask(task models.Task) (models.Task, error) {
	query := `INSERT INTO tasks (user_id, title, description, status) VALUES ($1, $2, $3, $4) RETURNING id, created_at, updated_at`
	err := DB.QueryRow(query, task.UserID, task.Title, task.Description, task.Status).
		Scan(&task.ID, &task.CreatedAt, &task.UpdatedAt)
	return task, err
}

// GetTasksByUserID возвращает задачи пользователя
func GetTasksByUserID(userID int) ([]models.Task, error) {
	query := `SELECT id, user_id, title, description, status, created_at, updated_at FROM tasks WHERE user_id=$1`
	rows, err := DB.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := []models.Task{}
	for rows.Next() {
		var t models.Task
		if err := rows.Scan(&t.ID, &t.UserID, &t.Title, &t.Description, &t.Status, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}
	return tasks, rows.Err()
}

// GetTaskByID возвращает задачу по ID
func GetTaskByID(id int) (models.Task, error) {
	var task models.Task
	query := `SELECT id, user_id, title, description, status, created_at, updated_at FROM tasks WHERE id=$1`
	err := DB.QueryRow(query, id).Scan(&task.ID, &task.UserID, &task.Title, &task.Description, &task.Status, &task.CreatedAt, &task.UpdatedAt)
	if err == sql.ErrNoRows {
		return task, errors.New("task not found")
	}
	return task, err
}

// UpdateTask обновляет задачу
func UpdateTask(id int, task models.Task) (models.Task, error) {
	query := `UPDATE tasks SET title=$1, description=$2, status=$3, updated_at=NOW() WHERE id=$4`
	_, err := DB.Exec(query, task.Title, task.Description, task.Status, id)
	return task, err
}

// DeleteTask удаляет задачу
func DeleteTask(id int) error {
	query := `DELETE FROM tasks WHERE id=$1`
	res, err := DB.Exec(query, id)
	if err != nil {
		return err
	}
	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return errors.New("task not found")
	}
	return nil
}
