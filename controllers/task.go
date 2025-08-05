package controllers

import (
	"net/http"
	"github.com/gin-gonic/gin"
	"github.com/tu-usuario/go-todo-api/db"
	"github.com/tu-usuario/go-todo-api/models"
)

// GetTasks - Obtener todas las tareas
func GetTasks(c *gin.Context) {
	var tasks []models.Task
	if err := database.DB.Find(&tasks).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al obtener las tareas"})
		return
	}
	c.JSON(http.StatusOK, tasks)
}

// CreateTask - Crear una nueva tarea
func CreateTask(c *gin.Context) {
	var task models.Task
	if err := c.ShouldBindJSON(&task); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Datos inválidos"})
		return
	}

	if task.Title == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "El título es obligatorio"})
		return
	}

	if err := database.DB.Create(&task).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al crear la tarea"})
		return
	}

	c.JSON(http.StatusCreated, task)
}

// GetTaskByID - Obtener una tarea por ID
func GetTaskByID(c *gin.Context) {
	id := c.Param("id")
	var task models.Task

	if err := database.DB.First(&task, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Tarea no encontrada"})
		return
	}

	c.JSON(http.StatusOK, task)
}

// UpdateTask - Actualizar una tarea existente
func UpdateTask(c *gin.Context) {
	id := c.Param("id")
	var task models.Task

	// Verificar si la tarea existe
	if err := database.DB.First(&task, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Tarea no encontrada"})
		return
	}

	// Actualizar datos
	if err := c.ShouldBindJSON(&task); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Datos inválidos"})
		return
	}

	if task.Title == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "El título es obligatorio"})
		return
	}

	if err := database.DB.Save(&task).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al actualizar la tarea"})
		return
	}

	c.JSON(http.StatusOK, task)
}

// DeleteTask - Eliminar una tarea
func DeleteTask(c *gin.Context) {
	id := c.Param("id")
	var task models.Task

	// Verificar si la tarea existe
	if err := database.DB.First(&task, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Tarea no encontrada"})
		return
	}

	if err := database.DB.Delete(&task).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al eliminar la tarea"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Tarea eliminada correctamente"})
}