package herramientas

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"mesa-ayuda/internal/nutricion"
	"mesa-ayuda/internal/sesion"
)

// Dos planes en memoria, uno de Ana y uno de Eva. Las pruebas del servidor
// MCP no necesitan base: prueban la puerta, no el almacén.
func servidorMCP(t *testing.T) (string, *nutricion.RepositorioMemoria) {
	t.Helper()
	repo := nutricion.NuevoRepositorioMemoria(map[uint]nutricion.PlanNutricional{
		1: {ID: 1, IdMascota: 1, Dueno: "Ana Cliente", Estado: "pendiente", Descripcion: "Dieta de Ana"},
		2: {ID: 2, IdMascota: 2, Dueno: "Eva Cliente", Estado: "pendiente", Descripcion: "Dieta de Eva"},
	})
	srv := httptest.NewServer(Manejador(Nuevo(nutricion.NuevoServicioPlanes(repo)), tokensDePrueba))
	t.Cleanup(srv.Close)
	return srv.URL + "/mcp", repo
}

var tokensDePrueba = sesion.NuevosTokens("secreto-de-las-pruebas-mcp")

func token(t *testing.T, nombre, rol string) string {
	tk, err := tokensDePrueba.Emitir(sesion.Usuario{ID: 1, Nombre: nombre, Rol: rol})
	if err != nil {
		t.Fatal(err)
	}
	return tk
}

// conBearer agrega la cabecera a cada petición, como el programa del hito.
type conBearer struct{ token string }

func (c conBearer) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("Authorization", "Bearer "+c.token)
	return http.DefaultTransport.RoundTrip(r)
}

// conectar abre una sesión con el cliente del SDK oficial. Con bearer,
// el token va en la cabecera; si no, en la dirección (?token=).
func conectar(t *testing.T, url, tk string, bearer bool) (*mcp.ClientSession, error) {
	t.Helper()
	transporte := &mcp.StreamableClientTransport{Endpoint: url, MaxRetries: -1}
	if bearer {
		transporte.HTTPClient = &http.Client{Transport: conBearer{tk}}
	} else if tk != "" {
		transporte.Endpoint += "?token=" + tk
	}
	cliente := mcp.NewClient(&mcp.Implementation{Name: "prueba", Version: "1"}, nil)
	sesion, err := cliente.Connect(context.Background(), transporte, nil)
	if err == nil {
		t.Cleanup(func() { sesion.Close() })
	}
	return sesion, err
}

func llamar(t *testing.T, s *mcp.ClientSession, nombre string, args map[string]any) *mcp.CallToolResult {
	t.Helper()
	res, err := s.CallTool(context.Background(), &mcp.CallToolParams{Name: nombre, Arguments: args})
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func texto(r *mcp.CallToolResult) string {
	var b strings.Builder
	for _, c := range r.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			b.WriteString(tc.Text)
		}
	}
	return b.String()
}

func TestListaLasHerramientasConDescripcionYParametros(t *testing.T) {
	url, _ := servidorMCP(t)
	s, err := conectar(t, url, token(t, "Ana Cliente", sesion.RolCliente), true)
	if err != nil {
		t.Fatal(err)
	}
	lista, err := s.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(lista.Tools) != 4 {
		t.Fatalf("hay %d herramientas, se esperaban 4", len(lista.Tools))
	}
	for _, h := range lista.Tools {
		esquema, _ := json.Marshal(h.InputSchema)
		if h.Description == "" || !strings.Contains(string(esquema), `"properties"`) {
			t.Errorf("%s: sin descripción o sin parámetros: %s", h.Name, esquema)
		}
	}
}

func TestCadaQuienVeSoloLoSuyo(t *testing.T) {
	url, _ := servidorMCP(t)
	for _, bearer := range []bool{true, false} { // con la cabecera y con ?token=
		s, err := conectar(t, url, token(t, "Eva Cliente", sesion.RolCliente), bearer)
		if err != nil {
			t.Fatalf("bearer=%v: %v", bearer, err)
		}
		res := llamar(t, s, "mis_planes", map[string]any{})
		if res.IsError || !strings.Contains(texto(res), `"dueno":"Eva Cliente"`) || strings.Contains(texto(res), "Ana") {
			t.Fatalf("bearer=%v, Eva ve: %s", bearer, texto(res))
		}
		if res := llamar(t, s, "ver_plan", map[string]any{"id": 1}); !res.IsError || !strings.HasPrefix(texto(res), "403") {
			t.Fatalf("bearer=%v, Eva abrió el plan de Ana: %s", bearer, texto(res))
		}
	}
}

func TestCrearPlanQuedaANombreDeLaPersona(t *testing.T) {
	url, _ := servidorMCP(t)
	s, _ := conectar(t, url, token(t, "Eva Cliente", sesion.RolCliente), true)
	res := llamar(t, s, "crear_plan", map[string]any{"id_mascota": 2, "descripcion": "Más fibra en la dieta"})
	if res.IsError || !strings.Contains(texto(res), `"dueno":"Eva Cliente"`) || !strings.Contains(texto(res), `"estado":"pendiente"`) {
		t.Fatalf("crear_plan: %s", texto(res))
	}
	if res := llamar(t, s, "crear_plan", map[string]any{"id_mascota": 2, "descripcion": ""}); !res.IsError || !strings.HasPrefix(texto(res), "422") {
		t.Fatalf("crear_plan vacío: %s", texto(res))
	}
}

func TestSinTokenSeRechaza(t *testing.T) {
	url, _ := servidorMCP(t)
	if _, err := conectar(t, url, "", false); err == nil {
		t.Fatal("sin token se conectó")
	}
	if _, err := conectar(t, url, "token-inventado", true); err == nil {
		t.Fatal("con un token inventado se conectó")
	}
}

func TestLaIANoPuedeMasQueLaPersona(t *testing.T) {
	url, repo := servidorMCP(t)
	ana, _ := conectar(t, url, token(t, "Ana Cliente", sesion.RolCliente), true)
	res := llamar(t, ana, "cambiar_estado", map[string]any{"id": 1, "estado": "activo"})
	if p, _ := repo.Obtener(1); !res.IsError || !strings.HasPrefix(texto(res), "403") || p.Estado != "pendiente" {
		t.Fatalf("Ana: %s · el plan quedó %s", texto(res), p.Estado)
	}
	luis, _ := conectar(t, url, token(t, "Luis Veterinario", sesion.RolVeterinario), false)
	if res := llamar(t, luis, "cambiar_estado", map[string]any{"id": 1, "estado": "activo"}); res.IsError {
		t.Fatalf("Luis: %s", texto(res))
	}
	// La misma máquina de estados: pagado solo lo pone un pago aprobado.
	if res := llamar(t, luis, "cambiar_estado", map[string]any{"id": 1, "estado": "pagado"}); !res.IsError || !strings.HasPrefix(texto(res), "422") {
		t.Fatalf("Luis, pasar a pagado a mano: %s", texto(res))
	}
	// Y de activo no se vuelve a pendiente.
	if res := llamar(t, luis, "cambiar_estado", map[string]any{"id": 1, "estado": "pendiente"}); !res.IsError || !strings.HasPrefix(texto(res), "422") {
		t.Fatalf("Luis, transición prohibida: %s", texto(res))
	}
}
