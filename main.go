//go:build !migrar

package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/go-chi/httprate"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"mesa-ayuda/internal/middleware"
	"mesa-ayuda/internal/nutricion"
	"mesa-ayuda/internal/respuesta"
	"mesa-ayuda/internal/sesion"
	"mesa-ayuda/internal/tickets"
)

// El mismo origen se utiliza tanto para CORS como para el WebSocket.
const origenFront = "http://localhost:5173"

func main() {
	r := chi.NewRouter()

	// CORS arriba de todo.
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{origenFront},
		AllowedMethods: []string{
			"GET",
			"POST",
			"PUT",
			"PATCH",
			"DELETE",
			"OPTIONS",
		},
		AllowedHeaders: []string{
			"Authorization",
			"Content-Type",
		},
		MaxAge: 300,
	}))

	// Obtiene la IP desde la conexión TCP.
	r.Use(chimiddleware.ClientIPFromRemoteAddr)

	r.Use(middleware.Registro)
	r.Use(middleware.Recuperacion)

	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		respuesta.Error(
			w,
			http.StatusNotFound,
			"ruta_inexistente",
			"la ruta no existe",
		)
	})

	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		respuesta.Error(
			w,
			http.StatusMethodNotAllowed,
			"metodo_no_permitido",
			"el método no está permitido en esta ruta",
		)
	})

	// ---------------------------------------------------------
	// Tickets: repositorio en memoria
	// ---------------------------------------------------------
	repoTickets := tickets.NuevoRepositorioMemoria()
	servicioTickets := tickets.NuevoServicio(repoTickets)

	r.Get("/tickets", servicioTickets.Listar)
	r.Post("/tickets", servicioTickets.Crear)
	r.Get("/tickets/{id}", servicioTickets.Obtener)
	r.Put("/tickets/{id}/estado", servicioTickets.ActualizarEstado)

	// ---------------------------------------------------------
	// Variables de entorno y autenticación
	// ---------------------------------------------------------
	secreto := os.Getenv("TOKEN_SECRETO")
	if secreto == "" {
		log.Fatal("falta la variable de entorno TOKEN_SECRETO")
	}

	tokens := sesion.NuevosTokens(secreto)

	manejadorSesion := &sesion.Manejador{
		DB:     nil,
		Tokens: tokens,
	}

	// Pública, pero limitada a 5 intentos por minuto por IP.
	r.With(
		httprate.LimitBy(5, time.Minute, porIP),
	).Post("/login", manejadorSesion.Login)

	// ---------------------------------------------------------
	// Conexión normal de la API a PostgreSQL
	// ---------------------------------------------------------
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("falta la variable de entorno DATABASE_URL")
	}

	db, err := gorm.Open(postgres.Open(databaseURL), &gorm.Config{})
	if err != nil {
		log.Fatal("no se pudo conectar con PostgreSQL: ", err)
	}

	// Las migraciones se realizan por separado con migrar.go.

	// ---------------------------------------------------------
	// Datos iniciales de prueba
	// ---------------------------------------------------------
	var cantidadPlanes int64

	if err := db.Model(&nutricion.PlanNutricional{}).
		Count(&cantidadPlanes).Error; err != nil {
		log.Fatal("no se pudieron contar los planes: ", err)
	}

	if cantidadPlanes == 0 {
		planesIniciales := []nutricion.PlanNutricional{
			{
				IdMascota:   1,
				Estado:      "finalizado",
				Descripcion: "Plan de prueba finalizado",
			},
			{
				IdMascota:   1,
				Estado:      "pendiente",
				Descripcion: "Plan de prueba pendiente",
			},
		}

		if err := db.Create(&planesIniciales).Error; err != nil {
			log.Fatal("no se pudieron crear los planes iniciales: ", err)
		}
	}

	// ---------------------------------------------------------
	// Repositorio híbrido: GORM + sqlc
	// ---------------------------------------------------------
	conexion, err := db.DB()
	if err != nil {
		log.Fatal("no se pudo obtener la conexión SQL: ", err)
	}

	repoGORM := nutricion.NuevoRepositorioGORM(db)

	repoSqlc := nutricion.NuevoRepositorioPlanesSqlc(
		repoGORM,
		conexion,
	)

	// Servicio de planes.
	servicioPlanes := nutricion.NuevoServicioPlanes(repoSqlc)

	// Conectar el repositorio de mascotas para identificar
	// al propietario de cada mascota.
	servicioPlanes.ConfigurarRepositorioMascotas(repoGORM)

	// ---------------------------------------------------------
	// Avisos en tiempo real por WebSocket
	// ---------------------------------------------------------
	avisos := nutricion.NuevosAvisos(tokens, origenFront)

	// El servicio avisa al propietario cuando cambia
	// el estado de su plan nutricional.
	servicioPlanes.AvisarCon(avisos)

	manejadorNutricion := &nutricion.Manejador{
		DB:       db,
		Tokens:   tokens,
		Servicio: servicioPlanes,
	}

	manejadorNutricion.Rutas(r, tokens)

	// La ruta WebSocket queda fuera del guardia.
	// El token se comprueba dentro de Conectar antes de Accept.
	r.Get("/ws", avisos.Conectar)

	// ---------------------------------------------------------
	// Ruta exclusiva para veterinarios
	// ---------------------------------------------------------
	r.With(
		sesion.Guardia(tokens),
		sesion.RequiereRol(sesion.RolVeterinario),
	).Get("/veterinario", func(w http.ResponseWriter, r *http.Request) {
		respuesta.Exito(w, http.StatusOK, map[string]string{
			"mensaje": "Acceso autorizado para veterinarios",
		})
	})

	log.Println("Servidor mesa de ayuda en :8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}

// porIP obtiene la IP que ClientIPFromRemoteAddr dejó en el contexto.
func porIP(r *http.Request) (string, error) {
	ip := chimiddleware.GetClientIP(r.Context())
	return httprate.CanonicalizeIP(ip), nil
}
