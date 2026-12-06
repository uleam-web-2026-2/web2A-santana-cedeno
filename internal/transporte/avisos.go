// Package transporte lleva los avisos del servicio hasta el navegador por
// WebSocket. Lo que sabe de HTTP queda aquí, no en el servicio.
package transporte

import (
	"context"
	"net/http"
	"sync"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"

	"mesa-ayuda/internal/nutricion"
	"mesa-ayuda/internal/respuesta"
	"mesa-ayuda/internal/sesion"
)

// conexion es una pestaña abierta: su canal y el rol con que inició sesión.
// El rol sale del token en Conectar (reto).
type conexion struct {
	canal chan nutricion.Aviso
	rol   string
}

// Avisos guarda, por persona (el Nombre del token), las conexiones abiertas.
// Una persona puede tener varias: el celular y la computadora.
type Avisos struct {
	tokens        *sesion.Tokens
	origen        string // el front que puede abrir el WebSocket (el mismo de CORS)
	rolAdministra string // el rol que se entera de los planes nuevos (reto)
	mu            sync.Mutex
	conexiones    map[string][]conexion
}

// Comprobación en tiempo de compilación: Avisos cumple nutricion.Avisador.
var _ nutricion.Avisador = (*Avisos)(nil)

// NuevosAvisos recibe los tokens para revisar la sesión, el origen del front
// y el rol que administra el negocio (el que recibe los planes nuevos).
func NuevosAvisos(tokens *sesion.Tokens, origen, rolAdministra string) *Avisos {
	return &Avisos{
		tokens:        tokens,
		origen:        origen,
		rolAdministra: rolAdministra,
		conexiones:    map[string][]conexion{},
	}
}

// Suscribir anota una conexión nueva de quien, con su rol.
func (a *Avisos) Suscribir(quien, rol string) chan nutricion.Aviso {
	c := make(chan nutricion.Aviso, 8)
	a.mu.Lock()
	defer a.mu.Unlock()
	a.conexiones[quien] = append(a.conexiones[quien], conexion{canal: c, rol: rol})
	return c
}

// Quitar borra la conexión cuando se cierra la pestaña.
func (a *Avisos) Quitar(quien string, c chan nutricion.Aviso) {
	a.mu.Lock()
	defer a.mu.Unlock()
	lista := a.conexiones[quien]
	for i := range lista {
		if lista[i].canal == c {
			a.conexiones[quien] = append(lista[:i], lista[i+1:]...)
			break
		}
	}
	if len(a.conexiones[quien]) == 0 {
		delete(a.conexiones, quien)
	}
}

// Enviar escribe solo en las conexiones de quien: el dueño del plan.
func (a *Avisos) Enviar(quien string, av nutricion.Aviso) {
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, c := range a.conexiones[quien] {
		entregar(c.canal, av)
	}
}

// EnviarAlNegocio (reto) escribe en las conexiones abiertas con el rol que
// administra. Nadie del otro rol lo recibe, y tampoco quien lo creó.
func (a *Avisos) EnviarAlNegocio(creador string, av nutricion.Aviso) {
	a.mu.Lock()
	defer a.mu.Unlock()
	for quien, lista := range a.conexiones {
		if quien == creador {
			continue
		}
		for _, c := range lista {
			if c.rol == a.rolAdministra {
				entregar(c.canal, av)
			}
		}
	}
}

// entregar no bloquea: si la conexión está lenta y su canal lleno, se pierde
// este aviso en lugar de frenar a todos los demás.
func entregar(c chan nutricion.Aviso, av nutricion.Aviso) {
	select {
	case c <- av:
	default:
	}
}

// Conectar: GET /ws?token=… Va FUERA del guardia: el navegador no deja
// poner Authorization en un WebSocket, así que el token se revisa aquí,
// antes de Accept.
func (a *Avisos) Conectar(w http.ResponseWriter, r *http.Request) {
	s, err := a.tokens.Leer(r.URL.Query().Get("token"))
	if err != nil {
		respuesta.Error(w, http.StatusUnauthorized, "sin_sesion", "sin sesión: falta el token o no es válido")
		return
	}

	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		OriginPatterns: []string{a.origen}, // el mismo origen que CORS
	})
	if err != nil {
		return // Accept ya respondió el error (403 si el origen no es el permitido)
	}
	defer conn.CloseNow()

	canal := a.Suscribir(s.Nombre, s.Rol)
	defer a.Quitar(s.Nombre, canal)

	// Este WebSocket solo envía. context.Background() y no r.Context(): así
	// ningún plazo de la petición corta la conexión abierta.
	ctx := conn.CloseRead(context.Background())
	for {
		select {
		case <-ctx.Done():
			return // cerró la pestaña
		case av := <-canal:
			if err := wsjson.Write(ctx, conn, av); err != nil {
				return
			}
		}
	}
}
