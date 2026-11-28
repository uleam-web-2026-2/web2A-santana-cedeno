package nutricion

import (
	"context"
	"net/http"
	"strconv"
	"sync"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"

	"mesa-ayuda/internal/respuesta"
	"mesa-ayuda/internal/sesion"
)

// Avisos guarda, por usuario, los canales de sus conexiones abiertas.
// Un mismo usuario puede tener varias conexiones al mismo tiempo.
type Avisos struct {
	tokens  *sesion.Tokens
	origen  string
	mu      sync.Mutex
	canales map[string][]chan Aviso
}

// NuevosAvisos crea el sistema de avisos.
func NuevosAvisos(tokens *sesion.Tokens, origen string) *Avisos {
	return &Avisos{
		tokens:  tokens,
		origen:  origen,
		canales: map[string][]chan Aviso{},
	}
}

// Suscribir agrega una conexión para un usuario.
func (a *Avisos) Suscribir(quien string) chan Aviso {
	c := make(chan Aviso, 8)

	a.mu.Lock()
	defer a.mu.Unlock()

	a.canales[quien] = append(a.canales[quien], c)

	return c
}

// Quitar elimina una conexión del usuario.
func (a *Avisos) Quitar(quien string, c chan Aviso) {
	a.mu.Lock()
	defer a.mu.Unlock()

	lista := a.canales[quien]

	for i := range lista {
		if lista[i] == c {
			a.canales[quien] = append(lista[:i], lista[i+1:]...)
			return
		}
	}
}

// Enviar escribe únicamente en las conexiones del usuario indicado.
// Este método cumple la interfaz Avisador.
func (a *Avisos) Enviar(quien string, av Aviso) {
	a.mu.Lock()
	defer a.mu.Unlock()

	for _, c := range a.canales[quien] {
		select {
		case c <- av:
		default:
			// Si la conexión está lenta, este aviso se pierde.
		}
	}
}

// Conectar maneja GET /ws?token=...
// El token se comprueba antes de aceptar la conexión WebSocket.
func (a *Avisos) Conectar(w http.ResponseWriter, r *http.Request) {
	s, err := a.tokens.Leer(r.URL.Query().Get("token"))
	if err != nil {
		respuesta.Error(
			w,
			http.StatusUnauthorized,
			"sin_sesion",
			"falta el token o no es válido",
		)
		return
	}

	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		OriginPatterns: []string{a.origen},
	})
	if err != nil {
		return
	}
	defer conn.CloseNow()

	// El servicio de planes identifica al propietario mediante IdUsuario.
	// Por eso el WebSocket utiliza exactamente la misma llave.
	quien := strconv.FormatUint(uint64(s.UsuarioID), 10)

	canal := a.Suscribir(quien)
	defer a.Quitar(quien, canal)

	// No usamos r.Context(), porque el timeout HTTP no debe cerrar
	// una conexión WebSocket que permanece abierta.
	ctx := conn.CloseRead(context.Background())

	for {
		select {
		case <-ctx.Done():
			return

		case av := <-canal:
			if err := wsjson.Write(ctx, conn, av); err != nil {
				return
			}
		}
	}
}
