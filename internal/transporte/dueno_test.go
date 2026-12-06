package transporte

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"mesa-ayuda/internal/nutricion"
	"mesa-ayuda/internal/sesion"
)

// El dueño sale del token: aunque el cuerpo traiga "dueno", se ignora.
func TestCrearPlanTomaElDuenoDelToken(t *testing.T) {
	token, err := tokensDePrueba.Emitir(sesion.Usuario{ID: 1, Nombre: "Ana Cliente", Rol: sesion.RolCliente})
	if err != nil {
		t.Fatal(err)
	}
	r := chi.NewRouter()
	(&Manejador{Planes: map[uint]nutricion.PlanNutricional{}}).Rutas(r, tokensDePrueba)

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
