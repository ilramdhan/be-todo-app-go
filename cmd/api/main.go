package main

import (
	"log"
	"todo-app/backend/internal/database"
	"todo-app/backend/internal/handler"
	"todo-app/backend/internal/repository"
	"todo-app/backend/internal/service"

	"github.com/gin-gonic/gin"
)

func main() {
	db := database.ConnectDB()
	defer db.Close(nil)

	todoRepo := repository.NewTodoRepository(db)
	todoService := service.NewTodoService(todoRepo)
	todoHandler := handler.NewTodoHandler(todoService)

	router := gin.Default()

	v1 := router.Group("/api/v1")
	{
		todos := v1.Group("/todos")
		{
			todos.GET("", todoHandler.GetTodos)
			todos.POST("", todoHandler.CreateTodo)
			todos.GET("/:id", todoHandler.GetTodoByID)
			todos.PUT("/:id", todoHandler.UpdateTodo)
			todos.DELETE("/:id", todoHandler.DeleteTodo)
		}
	}

	log.Println("Memulai server v3 pada port 8080...")
	err := router.Run(":8080")
	if err != nil {
		log.Fatalf("Gagal menjalankan server: %v", err)
	}
}
