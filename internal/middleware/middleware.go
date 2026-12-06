package middleware

import (
	"log"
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

func Registro(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		inicio := time.Now()
		g := &grabador{ResponseWriter: w, estado: http.StatusOK}
		next.ServeHTTP(g, r)
		log.Printf("%s %s - %d (%s)", r.Method, r.URL.Path, g.estado, time.Since(inicio))
	})
}

func Recuperacion(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if p := recover(); p != nil {
				log.Printf("PÁNICO en %s %s: %v", r.Method, r.URL.Path, p)
				respuesta.Error(w, http.StatusInternalServerError,
					"error_interno", "ocurrió un error inesperado")
			}
		}()
		next.ServeHTTP(w, r)
	})
}
