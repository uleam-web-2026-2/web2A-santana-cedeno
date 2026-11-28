package transporte

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"

	"mesa-ayuda/internal/middleware"
	"mesa-ayuda/internal/nutricion"
	"mesa-ayuda/internal/sesion"
)

const origenDePrueba = "http://localhost:5173"

var tokensDePrueba = sesion.NuevosTokens("secreto-solo-de-las-pruebas")

// servidorDeAvisos levanta un servidor de verdad, en un puerto libre, solo
// con la ruta /ws. Devuelve su dirección ws:// y los avisos, para enviar.
func servidorDeAvisos(t *testing.T) (string, *Avisos) {
	t.Helper()
	avisos := NuevosAvisos(tokensDePrueba, origenDePrueba)
	srv := httptest.NewServer(http.HandlerFunc(avisos.Conectar))
	t.Cleanup(srv.Close)
	return "ws" + strings.TrimPrefix(srv.URL, "http") + "/ws", avisos
}

// conectar abre el WebSocket como lo abriría el front: con el token en la
// dirección y el Origin del front. Devuelve la conexión o la respuesta.
func conectar(t *testing.T, url, nombre, rol, origen string) (*websocket.Conn, *http.Response, error) {
	t.Helper()
	if nombre != "" {
		token, err := tokensDePrueba.Emitir(sesion.Usuario{ID: 1, Nombre: nombre, Rol: rol})
		if err != nil {
			t.Fatal(err)
		}
		url += "?token=" + token
	}
	ctx, cancelar := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancelar()
	cabeceras := http.Header{}
	if origen != "" {
		cabeceras.Set("Origin", origen)
	}
	return websocket.Dial(ctx, url, &websocket.DialOptions{HTTPHeader: cabeceras})
}

// conectado abre la conexión y falla la prueba si no se pudo.
func conectado(t *testing.T, url, nombre, rol string) *websocket.Conn {
	t.Helper()
	c, _, err := conectar(t, url, nombre, rol, origenDePrueba)
	if err != nil {
		t.Fatalf("%s no se pudo conectar: %v", nombre, err)
	}
	t.Cleanup(func() { c.CloseNow() })
	return c
}

// leerAviso espera un aviso durante el plazo; ok es false si no llegó nada.
func leerAviso(c *websocket.Conn, plazo time.Duration) (nutricion.Aviso, bool) {
	ctx, cancelar := context.WithTimeout(context.Background(), plazo)
	defer cancelar()
	var av nutricion.Aviso
	err := wsjson.Read(ctx, c, &av)
	return av, err == nil
}

// En main.go, /ws pasa por middleware.Registro, que envuelve el
// ResponseWriter. Esta prueba comprueba que aun así el WebSocket se abre.
func TestWebSocketDetrasDelRegistroSeAbre(t *testing.T) {
	avisos := NuevosAvisos(tokensDePrueba, origenDePrueba)
	srv := httptest.NewServer(middleware.Registro(http.HandlerFunc(avisos.Conectar)))
	t.Cleanup(srv.Close)
	url := "ws" + strings.TrimPrefix(srv.URL, "http") + "/ws"

	c, resp, err := conectar(t, url, "Ana Cliente", sesion.RolCliente, origenDePrueba)
	if err != nil {
		t.Fatalf("detrás del registro no se abrió el WebSocket: %v (resp %v)", err, resp)
	}
	c.CloseNow()
	if resp.StatusCode != http.StatusSwitchingProtocols {
		t.Fatalf("se esperaba 101 y llegó %d", resp.StatusCode)
	}
}

func TestWebSocketSinTokenResponde401(t *testing.T) {
	url, _ := servidorDeAvisos(t)
	_, resp, err := conectar(t, url, "", "", origenDePrueba)
	if err == nil || resp == nil || resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("se esperaba 401 y llegó %v (err %v)", resp, err)
	}
}

func TestWebSocketDesdeOtroOrigenResponde403(t *testing.T) {
	url, _ := servidorDeAvisos(t)
	_, resp, err := conectar(t, url, "Ana Cliente", sesion.RolCliente, "http://malo.example")
	if err == nil || resp == nil || resp.StatusCode != http.StatusForbidden {
		t.Fatalf("se esperaba 403 y llegó %v (err %v)", resp, err)
	}
}

func TestElAvisoLlegaSoloALaDuena(t *testing.T) {
	url, avisos := servidorDeAvisos(t)
	ana := conectado(t, url, "Ana Cliente", sesion.RolCliente)
	eva := conectado(t, url, "Eva Cliente", sesion.RolCliente)
	time.Sleep(100 * time.Millisecond) // que las dos queden suscritas

	avisos.Enviar("Ana Cliente", nutricion.Aviso{Tipo: "estado_cambiado", ID: 7, Estado: "activo"})

	// A Ana le llega, con tipo e id.
	recibido, ok := leerAviso(ana, 2*time.Second)
	if !ok {
		t.Fatal("a Ana no le llegó el aviso")
	}
	if recibido.ID != 7 || recibido.Tipo != "estado_cambiado" {
		t.Fatalf("a Ana le llegó %+v", recibido)
	}
	// A Eva, del mismo rol, en medio segundo no le llega nada.
	if ajeno, ok := leerAviso(eva, 500*time.Millisecond); ok {
		t.Fatalf("a Eva le llegó un aviso de Ana: %+v", ajeno)
	}
}
