//go:build migrar

package main

import (
	"log"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"mesa-ayuda/internal/nutricion"
)

func main() {
	databaseURL := os.Getenv("DATABASE_ADMIN_URL")
	if databaseURL == "" {
		log.Fatal("falta la variable de entorno DATABASE_ADMIN_URL")
	}

	db, err := gorm.Open(postgres.Open(databaseURL), &gorm.Config{})
	if err != nil {
		log.Fatal("no se pudo conectar con PostgreSQL para migrar: ", err)
	}

	if err := db.AutoMigrate(
		&nutricion.Mascota{},
		&nutricion.PlanNutricional{},
	); err != nil {
		log.Fatal("no se pudieron migrar las tablas: ", err)
	}

	if err := db.Exec(`
		GRANT SELECT, INSERT, UPDATE
		ON TABLE mascotas, plan_nutricionals
		TO nutricion_api;
	`).Error; err != nil {
		log.Fatal("no se pudieron asignar permisos a las tablas: ", err)
	}

	if err := db.Exec(`
		GRANT USAGE, SELECT
		ON SEQUENCE mascotas_id_seq, plan_nutricionals_id_seq
		TO nutricion_api;
	`).Error; err != nil {
		log.Fatal("no se pudieron asignar permisos a las secuencias: ", err)
	}

	log.Println("migración completada correctamente")
}
