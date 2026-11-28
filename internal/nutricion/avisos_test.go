package nutricion

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"

	"mesa-ayuda/internal/sesion"
)

const origenDePrueba = "http://localhost:5173"

// servidorDeAvisos levanta un servidor real en un puerto libre
// únicamente para probar la conexión WebSocket.
func servidorDeAvisos(t *testing.T) (string, *Avisos) {
	t.Helper()

	avisos := NuevosAvisos(tokensDePrueba, origenDePrueba)

	srv := httptest.NewServer(
		http.HandlerFunc(avisos.Conectar),
	)

	t.Cleanup(srv.Close)

	return "ws" + strings.TrimPrefix(srv.URL, "http") + "/ws", avisos
}

// conectar abre el WebSocket como lo haría el front.
// El token viaja en la dirección y el Origin en la cabecera.
func conectar(
	t *testing.T,
	url string,
	id uint,
	nombre string,
	origen string,
) (*websocket.Conn, *http.Response, error) {
	t.Helper()

	if nombre != "" {
		token, err := tokensDePrueba.Emitir(
			sesion.Usuario{
				ID:     id,
				Nombre: nombre,
				Rol:    sesion.RolCliente,
			},
		)
		if err != nil {
			t.Fatal(err)
		}

		url += "?token=" + token
	}

	ctx, cancelar := context.WithTimeout(
		context.Background(),
		2*time.Second,
	)
	defer cancelar()

	cabeceras := http.Header{}

	if origen != "" {
		cabeceras.Set("Origin", origen)
	}

	return websocket.Dial(
		ctx,
		url,
		&websocket.DialOptions{
			HTTPHeader: cabeceras,
		},
	)
}

func TestWebSocketSinTokenResponde401(t *testing.T) {
	url, _ := servidorDeAvisos(t)

	_, resp, err := conectar(
		t,
		url,
		0,
		"",
		origenDePrueba,
	)

	if err == nil ||
		resp == nil ||
		resp.StatusCode != http.StatusUnauthorized {

		t.Fatalf(
			"se esperaba 401 y llegó %v (err %v)",
			resp,
			err,
		)
	}
}

func TestWebSocketDesdeOtroOrigenResponde403(t *testing.T) {
	url, _ := servidorDeAvisos(t)

	_, resp, err := conectar(
		t,
		url,
		1,
		"Ana Cliente",
		"http://malo.example",
	)

	if err == nil ||
		resp == nil ||
		resp.StatusCode != http.StatusForbidden {

		t.Fatalf(
			"se esperaba 403 y llegó %v (err %v)",
			resp,
			err,
		)
	}
}

func TestElAvisoLlegaSoloALaDuena(t *testing.T) {
	url, avisos := servidorDeAvisos(t)

	// Ana Cliente tiene ID 1.
	ana, _, err := conectar(
		t,
		url,
		1,
		"Ana Cliente",
		origenDePrueba,
	)
	if err != nil {
		t.Fatal(err)
	}
	defer ana.CloseNow()

	// Eva Cliente tiene ID 3.
	eva, _, err := conectar(
		t,
		url,
		3,
		"Eva Cliente",
		origenDePrueba,
	)
	if err != nil {
		t.Fatal(err)
	}
	defer eva.CloseNow()

	// Dejamos que las dos conexiones queden suscritas.
	time.Sleep(100 * time.Millisecond)

	// Nuestro ServicioPlanes identifica al propietario mediante IdUsuario.
	// Por eso Avisos utiliza "1" como llave para Ana.
	avisos.Enviar(
		"1",
		Aviso{
			Tipo:   "estado_cambiado",
			ID:     7,
			Estado: "activo",
		},
	)

	// A Ana debe llegarle el aviso.
	ctx, cancelar := context.WithTimeout(
		context.Background(),
		2*time.Second,
	)
	defer cancelar()

	var recibido Aviso

	if err := wsjson.Read(ctx, ana, &recibido); err != nil {
		t.Fatalf(
			"a Ana no le llegó el aviso: %v",
			err,
		)
	}

	if recibido.ID != 7 ||
		recibido.Tipo != "estado_cambiado" {

		t.Fatalf(
			"a Ana le llegó %+v",
			recibido,
		)
	}

	// A Eva no debe llegarle el aviso destinado a Ana.
	ctxEva, cancelarEva := context.WithTimeout(
		context.Background(),
		500*time.Millisecond,
	)
	defer cancelarEva()

	var ajeno Aviso

	if err := wsjson.Read(ctxEva, eva, &ajeno); err == nil {
		t.Fatalf(
			"a Eva le llegó un aviso de Ana: %+v",
			ajeno,
		)
	}
}
