package router

import (
	"github.com/egortolbaev/todo-api/internal/auth"
	"github.com/egortolbaev/todo-api/internal/handlers"
	"github.com/gin-gonic/gin"
)

// SetupRouter создает и настраивает маршруты HTTP сервера.
func SetupRouter() *gin.Engine {
	r := gin.Default() // Создаем новый роутер с дефолтными middleware (логирование, recovery)

	// Корневой маршрут возвращает простой JSON для проверки работы API
	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "Hello, Todo API!"})
	})

	// Регистрация и логин открыты
	r.POST("/register", handlers.Register)
	r.POST("/login", handlers.Login)

	// Все маршруты задач защищены JWT middleware
	taskGroup := r.Group("/tasks")
	taskGroup.Use(auth.JwtAuthMiddleware())
	{
		taskGroup.GET("/", handlers.GetTasks)
		taskGroup.POST("/", handlers.CreateTask)
		taskGroup.PUT("/:id", handlers.UpdateTask)
		taskGroup.DELETE("/:id", handlers.DeleteTask)
	}

	return r
}
