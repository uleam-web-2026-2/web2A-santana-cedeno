//go:build migrar

// Migración: go run -tags migrar .
// Corre con el administrador (DATABASE_ADMIN_URL). Crea o actualiza las
// tablas de la API, la cola, los permisos de los usuarios de mínimo
// privilegio y las cuentas iniciales. Se puede correr varias veces.
package main

import (
	"log/slog"
	"os"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"mesa-ayuda/internal/almacen"
	"mesa-ayuda/internal/nutricion"
	"mesa-ayuda/internal/sesion"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	databaseURL := os.Getenv("DATABASE_ADMIN_URL")
	if databaseURL == "" {
		detener("falta la variable de entorno DATABASE_ADMIN_URL", nil)
	}
	db, err := gorm.Open(postgres.Open(databaseURL), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		detener("no se pudo conectar con PostgreSQL para migrar", err)
	}

	// 1. Las tablas de la API.
	if err := db.AutoMigrate(
		&sesion.Usuario{},
		&almacen.Evento{},
		&nutricion.Mascota{},
		&nutricion.PlanNutricional{},
		&nutricion.DetalleNutricional{},
		&nutricion.Cita{},
		&nutricion.SolicitudPago{},
	); err != nil {
		detener("no se pudieron migrar las tablas", err)
	}

	// 2. La cola: la tabla de pendientes entre la API y pagos. Vive en su
	// propio esquema: pagos solo tiene permiso sobre él.
	for _, sql := range []string{
		`CREATE SCHEMA IF NOT EXISTS cola`,
		`CREATE TABLE IF NOT EXISTS cola.mensajes (
			id           bigserial PRIMARY KEY,
			tema         text NOT NULL,
			cuerpo       jsonb NOT NULL,
			creado_en    timestamptz NOT NULL DEFAULT now(),
			procesado_en timestamptz
		)`,
		`CREATE INDEX IF NOT EXISTS mensajes_pendientes
			ON cola.mensajes (tema, id) WHERE procesado_en IS NULL`,
	} {
		ejecutar(db, sql)
	}

	// La máquina de estados también en la base: un estado que no existe no
	// se puede guardar ni por un error del código.
	ejecutar(db, `ALTER TABLE plan_nutricionals DROP CONSTRAINT IF EXISTS plan_estado_valido`)
	ejecutar(db, `ALTER TABLE plan_nutricionals ADD CONSTRAINT plan_estado_valido
		CHECK (estado IN ('pendiente', 'activo', 'pagado', 'finalizado', 'cancelado'))`)

	// 3. pagos_cola: el usuario con el que el microservicio de pagos entra
	// a la cola. Solo si se dio su clave (CLAVE_COLA).
	if clave := os.Getenv("CLAVE_COLA"); clave != "" {
		// CREATE ROLE no acepta parámetros: la sentencia la arma PostgreSQL con
		// format(%L), que pone la clave entre comillas de forma segura.
		verbo := "CREATE"
		if existeRol(db, "pagos_cola") {
			verbo = "ALTER"
		}
		var sentencia string
		if err := db.Raw(`SELECT format('%s ROLE pagos_cola WITH LOGIN PASSWORD %L', ?::text, ?::text)`,
			verbo, clave).Scan(&sentencia).Error; err != nil {
			detener("no se pudo preparar el usuario de la cola", err)
		}
		ejecutar(db, sentencia)
	}
	if existeRol(db, "pagos_cola") {
		ejecutar(db, `GRANT USAGE ON SCHEMA cola TO pagos_cola`)
		ejecutar(db, `GRANT SELECT, INSERT, UPDATE ON cola.mensajes TO pagos_cola`)
		ejecutar(db, `GRANT USAGE, SELECT ON SEQUENCE cola.mensajes_id_seq TO pagos_cola`)
	}

	// 4. nutricion_api: la API lee y escribe sus tablas, sin borrar ni
	// cambiar su forma. Si el rol no existe (por ejemplo en Neon, donde la
	// API entra con el dueño), se omite.
	if existeRol(db, "nutricion_api") {
		ejecutar(db, `GRANT USAGE ON SCHEMA public, cola TO nutricion_api`)
		ejecutar(db, `GRANT SELECT, INSERT, UPDATE ON ALL TABLES IN SCHEMA public TO nutricion_api`)
		ejecutar(db, `GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO nutricion_api`)
		ejecutar(db, `GRANT SELECT, INSERT, UPDATE ON cola.mensajes TO nutricion_api`)
		ejecutar(db, `GRANT USAGE, SELECT ON SEQUENCE cola.mensajes_id_seq TO nutricion_api`)
	}

	// 5. Las cuentas iniciales (las del Hito 2) y la mascota de Ana. Solo
	// se crean si no existen: correr la migración otra vez no las cambia.
	sembrar(db)

	slog.Info("migración completada")
}

type cuenta struct {
	nombre, correo, rol, clave string
}

var iniciales = []cuenta{
	{"Ana Cliente", "ana@nutricion-mascotas.ec", sesion.RolCliente, "secreta"},
	{"Luis Veterinario", "luis@nutricion-mascotas.ec", sesion.RolVeterinario, "veterinario123"},
	{"Eva Cliente", "eva@nutricion-mascotas.ec", sesion.RolCliente, "eva-2026"},
}

func sembrar(db *gorm.DB) {
	for _, c := range iniciales {
		var n int64
		db.Model(&sesion.Usuario{}).Where("nombre = ?", c.nombre).Count(&n)
		if n > 0 {
			continue
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(c.clave), bcrypt.DefaultCost)
		if err != nil {
			detener("no se pudo generar el hash", err)
		}
		u := sesion.Usuario{Nombre: c.nombre, Correo: c.correo, Rol: c.rol, ClaveHash: string(hash), Origen: "directo"}
		if err := db.Create(&u).Error; err != nil {
			detener("no se pudo crear la cuenta inicial", err)
		}
		slog.Info("cuenta creada", "usuario", c.nombre, "rol", c.rol)
	}

	var mascotas int64
	db.Model(&nutricion.Mascota{}).Count(&mascotas)
	if mascotas > 0 {
		return
	}
	firulais := nutricion.Mascota{Nombre: "Firulais", Especie: "perro", Raza: "Mestizo", Peso: "18 kg",
		EstadoSalud: "Sano", Dueno: "Ana Cliente"}
	if err := db.Create(&firulais).Error; err != nil {
		detener("no se pudo crear la mascota inicial", err)
	}
	// Los dos planes que usan las seis peticiones del Hito 2.
	planes := []nutricion.PlanNutricional{
		{IdMascota: firulais.ID, Estado: "pendiente", Descripcion: "Control de peso con porciones medidas", Dueno: "Ana Cliente"},
		{IdMascota: firulais.ID, Estado: "pendiente", Descripcion: "Dieta alta en fibra", Dueno: "Ana Cliente"},
	}
	if err := db.Create(&planes).Error; err != nil {
		detener("no se pudieron crear los planes iniciales", err)
	}
	slog.Info("datos iniciales creados", "mascota", firulais.ID, "planes", len(planes))
}

func existeRol(db *gorm.DB, nombre string) bool {
	var n int64
	db.Raw(`SELECT count(*) FROM pg_roles WHERE rolname = ?`, nombre).Scan(&n)
	return n > 0
}

func ejecutar(db *gorm.DB, sql string) {
	if err := db.Exec(sql).Error; err != nil {
		detener("falló la migración", err)
	}
}

func detener(mensaje string, err error) {
	if err != nil {
		slog.Error(mensaje, "error", err.Error())
	} else {
		slog.Error(mensaje)
	}
	os.Exit(1)
}
