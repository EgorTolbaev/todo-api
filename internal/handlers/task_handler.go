package handlers

import (
	"net/http"
	"strconv"

	"github.com/egortolbaev/todo-api/internal/models"
	"github.com/egortolbaev/todo-api/internal/storage"
	"github.com/gin-gonic/gin"
)

// GetTasks возвращает список всех задач
func GetTasks(c *gin.Context) {
	// Получить user_id из контекста (его ранее положил middleware)
	userID, _ := c.Get("user_id")
	tasks, err := storage.GetTasksByUserID(userID.(int))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get tasks"})
		return
	}
	c.JSON(http.StatusOK, tasks)
}

// CreateTask создает новую задачу из JSON тела запроса
func CreateTask(c *gin.Context) {
	userID, _ := c.Get("user_id")

	var newTask models.Task
	if err := c.ShouldBindJSON(&newTask); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	newTask.UserID = userID.(int)
	createdTask, err := storage.AddTask(newTask)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create task"})
		return
	}
	c.JSON(http.StatusCreated, createdTask)
}

// UpdateTask обновляет существующую задачу по ID (параметр URL)
func UpdateTask(c *gin.Context) {
	userID, _ := c.Get("user_id")
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid task ID"})
		return
	}

	oldTask, err := storage.GetTaskByID(id)
	if err != nil || oldTask.UserID != userID.(int) {
		c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
		return
	}

	var updatedTask models.Task
	if err := c.ShouldBindJSON(&updatedTask); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	updatedTask.UserID = userID.(int) // user_id не изменяем!
	task, err := storage.UpdateTask(id, updatedTask)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, task)
}

// DeleteTask удаляет задачу по ID
func DeleteTask(c *gin.Context) {
	userID, _ := c.Get("user_id")
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid task ID"})
		return
	}
	oldTask, err := storage.GetTaskByID(id)
	if err != nil || oldTask.UserID != userID.(int) {
		c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
		return
	}
	err = storage.DeleteTask(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}
