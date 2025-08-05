package main

import (
	"os"
	"github.com/gin-gonic/gin"
	"github.com/tu-usuario/go-todo-api/controllers"
	"github.com/tu-usuario/go-todo-api/db"
	"github.com/tu-usuario/go-todo-api/models"
)

func main() {
	// Configurar PostgreSQL
	database.Connect()
	database.DB.AutoMigrate(&models.Task{})  // Crear tabla "tasks" si no existe

	// Configurar rutas
	router := gin.Default()

	// Endpoints
	router.GET("/tasks", controllers.GetTasks)
	router.POST("/tasks", controllers.CreateTask)
	router.GET("/tasks/:id", controllers.GetTaskByID)
	router.PUT("/tasks/:id", controllers.UpdateTask)
	router.DELETE("/tasks/:id", controllers.DeleteTask)

	// Iniciar servidor
	port := os.Getenv("PORT")
    if port == "" {
        port = "8080" // Puerto por defecto local
    }
    router.Run(":" + port)
}