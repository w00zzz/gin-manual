package models

import "gorm.io/gorm"

type Task struct {
	gorm.Model
	Title  string `json:"title" gorm:"not null"`       // Campo obligatorio
	Status string `json:"status" gorm:"default:pending"` // Valor por defecto
}