package database

import (
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect() {
	dsn := "host=postgresql-w00zzztestpage.alwaysdata.net user=w00zzztestpage_postgres password=postgres dbname=w00zzztestpage_db port=5432 sslmode=require"
	// Ejemplo: "host=localhost user=postgres password=123 dbname=todo_db port=5432"

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("No se pudo conectar a PostgreSQL")
	}
	DB = db
}