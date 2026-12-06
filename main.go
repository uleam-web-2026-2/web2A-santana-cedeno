//go:build !migrar

package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/go-chi/httprate"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"mesa-ayuda/internal/almacen"
	"mesa-ayuda/internal/asistente"
	"mesa-ayuda/internal/cola"
	"mesa-ayuda/internal/consultas"
	"mesa-ayuda/internal/cuentas"
	"mesa-ayuda/internal/herramientas"
	"mesa-ayuda/internal/middleware"
	"mesa-ayuda/internal/modelos"
	"mesa-ayuda/internal/nutricion"
	"mesa-ayuda/internal/respuesta"
	"mesa-ayuda/internal/sesion"
	"mesa-ayuda/internal/tickets"
	"mesa-ayuda/internal/transporte"
)

func main() {
	// Registro estructurado: una línea JSON por evento, a la salida estándar
	// (Render la muestra en «Logs»). Nunca se registran claves ni tokens.
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	// ---------------------------------------------------------
	// Configuración: todo sale de variables de entorno
	// ---------------------------------------------------------
	secreto := requerida("TOKEN_SECRETO")
	databaseURL := requerida("DATABASE_URL")
	// ORIGEN_CLIENTE: la dirección del cliente web (CORS y WebSocket),
	// tal como aparece en la barra del navegador, sin «/» al final.
	origenCliente := conDefecto("ORIGEN_CLIENTE", "http://localhost:5173")
	puerto := conDefecto("PORT", "8080") // Render pone PORT
	limiteIA, err := strconv.Atoi(conDefecto("LIMITE_IA_POR_HORA", "10"))
	if err != nil || limiteIA < 1 || limiteIA > 20 {
		fallar("LIMITE_IA_POR_HORA debe ser un entero de 1 a 20")
	}

	r := chi.NewRouter()

	// CORS arriba de todo.
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{origenCliente},
		AllowedMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"Authorization", "Content-Type", "Mcp-Session-Id", "Mcp-Protocol-Version"},
		MaxAge:         300,
	}))

	// La IP del cliente, para limitar los intentos de login y de registro.
	// En la máquina, la de la conexión TCP. En Render hay un proxy delante:
	// PROXIES_DE_CONFIANZA=1 toma la IP que el proxy anotó en X-Forwarded-For.
	if n, _ := strconv.Atoi(os.Getenv("PROXIES_DE_CONFIANZA")); n > 0 {
		r.Use(chimiddleware.ClientIPFromXFFTrustedProxies(n))
	} else {
		r.Use(chimiddleware.ClientIPFromRemoteAddr)
	}

	r.Use(middleware.Registro)
	r.Use(middleware.Recuperacion)

	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		respuesta.Error(w, http.StatusNotFound, "ruta_inexistente", "la ruta no existe")
	})
	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		respuesta.Error(w, http.StatusMethodNotAllowed, "metodo_no_permitido", "el método no está permitido en esta ruta")
	})

	// Para saber si la API está viva (Render y el programa del hito).
	r.Get("/salud", func(w http.ResponseWriter, _ *http.Request) {
		respuesta.Exito(w, http.StatusOK, map[string]string{"estado": "ok"})
	})

	// ---------------------------------------------------------
	// Tickets: repositorio en memoria (talleres anteriores)
	// ---------------------------------------------------------
	repoTickets := tickets.NuevoRepositorioMemoria()
	servicioTickets := tickets.NuevoServicio(repoTickets)
	r.Get("/tickets", servicioTickets.Listar)
	r.Post("/tickets", servicioTickets.Crear)
	r.Get("/tickets/{id}", servicioTickets.Obtener)
	r.Put("/tickets/{id}/estado", servicioTickets.ActualizarEstado)

	// ---------------------------------------------------------
	// Conexión de la API a PostgreSQL (usuario de mínimo privilegio).
	// La API no migra: las tablas las crea migrar.go con el administrador.
	// ---------------------------------------------------------
	db, err := gorm.Open(postgres.Open(databaseURL), &gorm.Config{
		TranslateError: true, // ErrDuplicatedKey al repetir nombre o correo
		Logger:         logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		fallar("no se pudo conectar con PostgreSQL", "error", err.Error())
	}
	conexion, err := db.DB()
	if err != nil {
		fallar("no se pudo obtener la conexión SQL", "error", err.Error())
	}

	tokens := sesion.NuevosTokens(secreto)

	// ---------------------------------------------------------
	// Cuentas: registro e inicio de sesión
	// ---------------------------------------------------------
	usuarios := &almacen.Usuarios{DB: db}
	puertaCuentas := &transporte.Cuentas{Servicio: cuentas.NuevoServicio(usuarios), Tokens: tokens}
	// Públicas, pero limitadas por IP: 15 intentos de login por minuto (el
	// 16.º seguido ya es 429) y 30 registros por hora.
	r.With(httprate.LimitBy(15, time.Minute, porIP)).Post("/login", puertaCuentas.Login)
	r.With(httprate.LimitBy(30, time.Hour, porIP)).Post("/registro", puertaCuentas.Registrar)

	// ---------------------------------------------------------
	// Planes: repositorio híbrido GORM + sqlc, servicio y avisos
	// ---------------------------------------------------------
	repoPlanes := almacen.NuevoRepositorioPlanesSqlc(almacen.NuevoRepositorioGORM(db), conexion)
	servicioPlanes := nutricion.NuevoServicioPlanes(repoPlanes)
	servicioPlanes.DetallesCon(&almacen.Detalles{DB: db})
	servicioPlanes.CobrarCon(&almacen.Pagos{DB: db})
	servicioPlanes.EmbudoCon(usuarios)

	// Los avisos: el servicio avisa al dueño cuando cambia su plan o se
	// resuelve su pago, y a los veterinarios cuando se crea un plan.
	avisos := transporte.NuevosAvisos(tokens, origenCliente, sesion.RolVeterinario)
	servicioPlanes.AvisarCon(avisos)

	servicioClinica := nutricion.NuevoServicioClinica(&almacen.Mascotas{DB: db}, &almacen.Citas{DB: db})

	manejador := &transporte.Manejador{Servicio: servicioPlanes, Clinica: servicioClinica}
	manejador.Rutas(r, tokens)
	manejador.RutasDePago(r, tokens)

	// Fuera del guardia: el navegador no deja poner Authorization en un
	// WebSocket, así que el token va en la dirección y lo revisa Conectar.
	r.Get("/ws", avisos.Conectar)

	// ---------------------------------------------------------
	// Pagos: la respuesta del microservicio llega por la cola
	// ---------------------------------------------------------
	go cola.Escuchar(context.Background(), conexion, nutricion.TemaCobroResuelto,
		2*time.Second, transporte.AtenderCobros(servicioPlanes))

	// ---------------------------------------------------------
	// IA: el proveedor sale de PROVEEDOR_IA; el negocio no lo sabe.
	// El modelo tiene 12 s, menos que el WriteTimeout del servidor.
	// ---------------------------------------------------------
	modelo, err := modelos.Elegir(os.Getenv)
	if err != nil {
		fallar("configuración de la IA", "error", err.Error())
	}
	ayudante := asistente.Nuevo(modelo, 12*time.Second)
	(&transporte.Asistente{Asistente: ayudante, Limite: limiteIA}).Rutas(r, tokens)

	// ---------------------------------------------------------
	// MCP: otra puerta al mismo servicio, con el mismo token. Va en el
	// mismo programa: lo que hace la IA dispara el mismo aviso.
	// ---------------------------------------------------------
	r.Handle("/mcp", herramientas.Manejador(herramientas.Nuevo(servicioPlanes), tokens))

	// ---------------------------------------------------------
	// GraphQL: reportes del veterinario, con límite de profundidad
	// ---------------------------------------------------------
	r.With(sesion.Guardia(tokens), sesion.RequiereRol(sesion.RolVeterinario)).
		Handle("/graphql", consultas.Manejador(&consultas.Raiz{
			Reportes:       nutricion.NuevoServicioReportes(&almacen.Reportes{DB: db}),
			ServicioPlanes: servicioPlanes,
			Clinica:        servicioClinica,
		}))

	// Ruta exclusiva para veterinarios (Hito 2).
	r.With(
		sesion.Guardia(tokens),
		sesion.RequiereRol(sesion.RolVeterinario),
	).Get("/veterinario", func(w http.ResponseWriter, r *http.Request) {
		respuesta.Exito(w, http.StatusOK, map[string]string{"mensaje": "Acceso autorizado para veterinarios"})
	})

	servidor := &http.Server{
		Addr:              ":" + puerto,
		Handler:           r,
		ReadHeaderTimeout: 10 * time.Second,
	}
	slog.Info("servidor iniciado", "puerto", puerto, "origen_cliente", origenCliente)
	if err := servidor.ListenAndServe(); err != nil {
		fallar("el servidor se detuvo", "error", err.Error())
	}
}

// porIP obtiene la IP que ClientIPFromRemoteAddr dejó en el contexto
// y la utiliza como clave del limitador.
func porIP(r *http.Request) (string, error) {
	ip := chimiddleware.GetClientIP(r.Context())
	return httprate.CanonicalizeIP(ip), nil
}

func requerida(nombre string) string {
	v := os.Getenv(nombre)
	if v == "" {
		fallar("falta una variable de entorno", "variable", nombre)
	}
	return v
}

func conDefecto(nombre, porDefecto string) string {
	if v := os.Getenv(nombre); v != "" {
		return v
	}
	return porDefecto
}

func fallar(mensaje string, atributos ...any) {
	slog.Error(mensaje, atributos...)
	os.Exit(1)
}
