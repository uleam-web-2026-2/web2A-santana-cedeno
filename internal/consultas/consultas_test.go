package consultas

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"mesa-ayuda/internal/nutricion"
	"mesa-ayuda/internal/sesion"
)

type reportesFalsos struct{}

func (reportesFalsos) PlanesPorEstado() ([]nutricion.Conteo, error) {
	return []nutricion.Conteo{{Estado: "activo", Cantidad: 2}}, nil
}
func (reportesFalsos) VentasPorEstado() ([]nutricion.Venta, error) {
	return []nutricion.Venta{{Estado: "aprobado", Cantidad: 1, MontoCobrado: 2250}}, nil
}
func (reportesFalsos) Embudo() ([]nutricion.FilaEmbudo, error) {
	return []nutricion.FilaEmbudo{{Origen: "instagram", Llegaron: 5, Registrados: 3, ConCupon: 1}}, nil
}

var tokens = sesion.NuevosTokens("secreto-de-las-pruebas-graphql")

func servidor(t *testing.T) http.Handler {
	t.Helper()
	mem := nutricion.NuevaMemoriaClinica()
	clinica := nutricion.NuevoServicioClinica(mem.Mascotas(), mem.Citas())
	if _, err := clinica.RegistrarMascota(nutricion.Quien{Nombre: "Ana Cliente"},
		nutricion.Mascota{Nombre: "Firulais", Especie: "perro"}); err != nil {
		t.Fatal(err)
	}
	planes := nutricion.NuevoServicioPlanes(nutricion.NuevoRepositorioMemoria(map[uint]nutricion.PlanNutricional{
		1: {ID: 1, IdMascota: 1, Dueno: "Ana Cliente", Estado: "activo", Descripcion: "Dieta"},
	}))
	r := chi.NewRouter()
	r.With(sesion.Guardia(tokens)).Handle("/graphql", Manejador(&Raiz{
		Reportes: nutricion.NuevoServicioReportes(reportesFalsos{}), ServicioPlanes: planes, Clinica: clinica}))
	return r
}

func consultar(t *testing.T, h http.Handler, rol, consulta string) (int, string) {
	t.Helper()
	tk, err := tokens.Emitir(sesion.Usuario{ID: 2, Nombre: "Persona", Rol: rol})
	if err != nil {
		t.Fatal(err)
	}
	cuerpo := `{"query":` + strings.ReplaceAll(`"`+consulta+`"`, "\n", " ") + `}`
	pet := httptest.NewRequest(http.MethodPost, "/graphql", strings.NewReader(cuerpo))
	pet.Header.Set("Authorization", "Bearer "+tk)
	pet.Header.Set("Content-Type", "application/json")
	res := httptest.NewRecorder()
	h.ServeHTTP(res, pet)
	return res.Code, res.Body.String()
}

func TestReportesDelVeterinario(t *testing.T) {
	_, cuerpo := consultar(t, servidor(t), sesion.RolVeterinario,
		"{ planesPorEstado { estado cantidad } ventasPorEstado { estado montoCobrado } embudo { origen conCupon } }")
	for _, se := range []string{`"cantidad":2`, `"montoCobrado":2250`, `"origen":"instagram"`} {
		if !strings.Contains(cuerpo, se) {
			t.Fatalf("falta %s en %s", se, cuerpo)
		}
	}
}

func TestElClienteNoVeReportes(t *testing.T) {
	_, cuerpo := consultar(t, servidor(t), sesion.RolCliente, "{ planesPorEstado { estado } planes { id } }")
	if !strings.Contains(cuerpo, "403") || strings.Contains(cuerpo, `"cantidad"`) {
		t.Fatalf("el cliente vio los reportes: %s", cuerpo)
	}
}

func TestElCicloFunciona(t *testing.T) {
	_, cuerpo := consultar(t, servidor(t), sesion.RolVeterinario, "{ planes { id mascota { nombre planes { id } } } }")
	if !strings.Contains(cuerpo, `"nombre":"Firulais"`) || strings.Contains(cuerpo, "errors") {
		t.Fatalf("ciclo: %s", cuerpo)
	}
}

func TestConsultaDemasiadoHondaSeRechaza(t *testing.T) {
	honda := "{ planes { mascota { planes { mascota { planes { mascota { planes { id } } } } } } } }"
	_, cuerpo := consultar(t, servidor(t), sesion.RolVeterinario, honda)
	if !strings.Contains(cuerpo, "errors") || strings.Contains(cuerpo, `"data":{"planes"`) {
		t.Fatalf("la consulta de profundidad 8 tenía que rechazarse: %s", cuerpo)
	}
}
