package middleware

import (
	"log/slog"
	"net/http"
	"time"

	"mesa-ayuda/internal/respuesta"
)

type grabador struct {
	http.ResponseWriter
	estado int
}

func (g *grabador) WriteHeader(codigo int) {
	g.estado = codigo
	g.ResponseWriter.WriteHeader(codigo)
}

// Unwrap deja ver el ResponseWriter original. Sin esto, websocket.Accept
// no encuentra el http.Hijacker y /ws no podría abrir la conexión.
func (g *grabador) Unwrap() http.ResponseWriter {
	return g.ResponseWriter
}

// Registro deja una línea JSON por petición. Solo la ruta, nunca la
// dirección completa: /ws y /mcp pueden traer el token en ?token=.
func Registro(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		inicio := time.Now()
		g := &grabador{ResponseWriter: w, estado: http.StatusOK}
		next.ServeHTTP(g, r)
		slog.Info("peticion",
			"metodo", r.Method,
			"ruta", r.URL.Path,
			"estado", g.estado,
			"ms", time.Since(inicio).Milliseconds(),
		)
	})
}

func Recuperacion(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if p := recover(); p != nil {
				slog.Error("panico", "metodo", r.Method, "ruta", r.URL.Path, "detalle", p)
				respuesta.Error(w, http.StatusInternalServerError,
					"error_interno", "ocurrió un error inesperado")
			}
		}()
		next.ServeHTTP(w, r)
	})
}
