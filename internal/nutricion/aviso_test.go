package nutricion

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"mesa-ayuda/internal/sesion"
)

// avisadorFalso anota a quién se le avisó, sin WebSocket.
type avisadorFalso struct {
	quien  []string
	avisos []Aviso
	// lo que se envió al negocio (reto)
	creadores []string
	nuevos    []Aviso
}

func (a *avisadorFalso) Enviar(quien string, av Aviso) {
	a.quien = append(a.quien, quien)
	a.avisos = append(a.avisos, av)
}

func (a *avisadorFalso) EnviarAlNegocio(creador string, av Aviso) {
	a.creadores = append(a.creadores, creador)
	a.nuevos = append(a.nuevos, av)
}

// servicioConAvisos arma el servicio con un repositorio en memoria que
// tiene un plan pendiente de Ana Cliente, y un avisador falso.
func servicioConAvisos() (*ServicioPlanes, *avisadorFalso) {
	repo := NuevoRepositorioMemoria(map[uint]PlanNutricional{
		7: {ID: 7, IdMascota: 1, Estado: "pendiente", Dueno: "Ana Cliente"},
	})
	av := &avisadorFalso{}
	s := NuevoServicioPlanes(repo)
	s.AvisarCon(av)
	return s, av
}

func TestCambiarEstadoAvisaALaDuena(t *testing.T) {
	s, av := servicioConAvisos()

	if _, err := s.CambiarEstado(7, "activo"); err != nil {
		t.Fatal(err)
	}
	if len(av.quien) != 1 || av.quien[0] != "Ana Cliente" {
		t.Fatalf("se esperaba un aviso para Ana Cliente y se avisó a %v", av.quien)
	}
	if av.avisos[0].ID != 7 || av.avisos[0].Tipo != "estado_cambiado" || av.avisos[0].Estado != "activo" {
		t.Fatalf("el aviso tiene que traer tipo, id y estado: %+v", av.avisos[0])
	}
}

func TestTransicionProhibidaNoAvisa(t *testing.T) {
	s, av := servicioConAvisos()

	// De pendiente a finalizado no se puede pasar.
	if _, err := s.CambiarEstado(7, "finalizado"); err == nil {
		t.Fatal("de pendiente a finalizado tenía que fallar")
	}
	if len(av.quien) != 0 {
		t.Fatalf("no cambió nada y se avisó a %v", av.quien)
	}
}

// Reto: crear un plan le avisa al negocio, con el creador para excluirlo.
// El servicio no nombra ningún rol: solo llama a EnviarAlNegocio.
func TestRetoCrearAvisaAlNegocio(t *testing.T) {
	s, av := servicioConAvisos()

	creado, err := s.Crear(PlanNutricional{IdMascota: 1, Descripcion: "Dieta", Dueno: "Ana Cliente"})
	if err != nil {
		t.Fatal(err)
	}
	if len(av.nuevos) != 1 || av.nuevos[0].Tipo != "plan_nuevo" || av.nuevos[0].ID != creado.ID {
		t.Fatalf("se esperaba un aviso plan_nuevo con id %d y llegó %+v", creado.ID, av.nuevos)
	}
	if av.creadores[0] != "Ana Cliente" {
		t.Fatalf("el creador tiene que ser Ana Cliente y fue %q", av.creadores[0])
	}
	if len(av.quien) != 0 {
		t.Fatalf("crear no le avisa al dueño por Enviar, y se avisó a %v", av.quien)
	}
}

// El dueño sale del token: aunque el cuerpo traiga "dueno", se ignora.
func TestCrearPlanTomaElDuenoDelToken(t *testing.T) {
	token, err := tokensDePrueba.Emitir(sesion.Usuario{ID: 1, Nombre: "Ana Cliente", Rol: sesion.RolCliente})
	if err != nil {
		t.Fatal(err)
	}
	r := chi.NewRouter()
	(&Manejador{Planes: map[uint]PlanNutricional{}}).Rutas(r, tokensDePrueba)

	cuerpo := `{"id_mascota":1,"descripcion":"Dieta","dueno":"Otra Persona"}`
	pet := httptest.NewRequest(http.MethodPost, "/planes", strings.NewReader(cuerpo))
	pet.Header.Set("Authorization", "Bearer "+token)
	pet.Header.Set("Content-Type", "application/json")
	res := httptest.NewRecorder()
	r.ServeHTTP(res, pet)

	if res.Code != http.StatusCreated {
		t.Fatalf("se esperaba 201 y llegó %d: %s", res.Code, res.Body.String())
	}
	if !strings.Contains(res.Body.String(), `"dueno":"Ana Cliente"`) {
		t.Fatalf("el plan tenía que quedar a nombre de Ana Cliente: %s", res.Body.String())
	}
}

func TestSinAvisadorElServicioNoAvisa(t *testing.T) {
	repo := NuevoRepositorioMemoria(map[uint]PlanNutricional{
		7: {ID: 7, Estado: "pendiente", Dueno: "Ana Cliente"},
	})
	s := NuevoServicioPlanes(repo) // sin AvisarCon

	if _, err := s.CambiarEstado(7, "activo"); err != nil {
		t.Fatalf("sin avisador el servicio tiene que funcionar igual: %v", err)
	}
}
