package transporte

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"mesa-ayuda/internal/nutricion"
	"mesa-ayuda/internal/sesion"
)

// El cambio del cliente: el pago en efectivo (criterio 8) y cancelar con
// el pago por confirmar (criterio 9). Todo por HTTP, con los repositorios
// en memoria y un reloj que la prueba adelanta: nadie espera 2 horas.

// avisosAnotados guarda los avisos en vez de mandarlos por WebSocket.
type avisosAnotados struct {
	mu    sync.Mutex
	lista []string
}

func (a *avisosAnotados) Enviar(quien string, av nutricion.Aviso) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.lista = append(a.lista, quien+":"+av.Tipo)
}
func (a *avisosAnotados) EnviarAlNegocio(string, nutricion.Aviso) {}

func (a *avisosAnotados) recibio(quien, tipo string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, x := range a.lista {
		if x == quien+":"+tipo {
			return true
		}
	}
	return false
}

type escenario struct {
	t        *testing.T
	r        chi.Router
	servicio *nutricion.ServicioPlanes
	reloj    time.Time
	pagos    *nutricion.MemoriaPagos
	avisos   *avisosAnotados
	cliente  string
	vet      string
}

// nuevoEscenario: Ana Cliente tiene el plan 1, que el veterinario ya activó.
func nuevoEscenario(t *testing.T) *escenario {
	t.Helper()
	e := &escenario{t: t, reloj: time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC),
		pagos: nutricion.NuevaMemoriaPagos(), avisos: &avisosAnotados{}}
	servicio := nutricion.NuevoServicioPlanes(nutricion.NuevoRepositorioMemoria(map[uint]nutricion.PlanNutricional{
		1: {ID: 1, IdMascota: 1, Estado: "activo", Descripcion: "Bajar de peso", Dueno: "Ana Cliente"},
	}))
	servicio.CobrarCon(e.pagos)
	servicio.AvisarCon(e.avisos)
	servicio.RelojCon(func() time.Time { return e.reloj })

	r := chi.NewRouter()
	m := &Manejador{Servicio: servicio}
	m.Rutas(r, tokensDePrueba)
	m.RutasDePago(r, tokensDePrueba)
	e.r, e.servicio = r, servicio
	e.cliente = e.token("Ana Cliente", sesion.RolCliente)
	e.vet = e.token("Luis Veterinario", sesion.RolVeterinario)
	return e
}

func (e *escenario) token(nombre, rol string) string {
	e.t.Helper()
	tk, err := tokensDePrueba.Emitir(sesion.Usuario{ID: 1, Nombre: nombre, Rol: rol})
	if err != nil {
		e.t.Fatal(err)
	}
	return tk
}

// pedir hace la petición y devuelve el código y el campo «datos» (o «error»).
func (e *escenario) pedir(token, metodo, ruta, cuerpo string) (int, map[string]any) {
	e.t.Helper()
	pet := httptest.NewRequest(metodo, ruta, strings.NewReader(cuerpo))
	pet.Header.Set("Authorization", "Bearer "+token)
	if cuerpo != "" {
		pet.Header.Set("Content-Type", "application/json")
	}
	res := httptest.NewRecorder()
	e.r.ServeHTTP(res, pet)
	var sobre struct {
		Datos map[string]any `json:"datos"`
		Error map[string]any `json:"error"`
	}
	_ = json.Unmarshal(res.Body.Bytes(), &sobre)
	if sobre.Datos == nil {
		return res.Code, sobre.Error
	}
	return res.Code, sobre.Datos
}

func (e *escenario) estadoDelPlan() string {
	e.t.Helper()
	_, plan := e.pedir(e.cliente, http.MethodGet, "/planes/1", "")
	return plan["estado"].(string)
}

func (e *escenario) estadoDelPago() string {
	e.t.Helper()
	_, pago := e.pedir(e.cliente, http.MethodGet, "/planes/1/pago", "")
	return pago["estado"].(string)
}

func (e *escenario) quiere(que string, llego, esperado any) {
	e.t.Helper()
	if llego != esperado {
		e.t.Fatalf("%s: se esperaba %v y llegó %v", que, esperado, llego)
	}
}

const efectivo = `{"medio":"efectivo"}`

// Criterio 8: en efectivo, el pago queda por confirmar y el plan no cambia;
// solo el veterinario lo confirma (sin comprobante), el plan pasa a pagado
// con su aviso, y un plan pagado no se vuelve a pagar por ningún medio.
func TestCriterio8_EfectivoLoConfirmaElVeterinario(t *testing.T) {
	e := nuevoEscenario(t)

	codigo, pago := e.pedir(e.cliente, http.MethodPost, "/planes/1/pago", efectivo)
	e.quiere("pagar en efectivo", codigo, http.StatusAccepted)
	e.quiere("medio", pago["medio"], "efectivo")
	e.quiere("estado del pago", pago["estado"], "por_confirmar")
	e.quiere("vence a las 2 horas", pago["vence_en"], "2026-12-07T12:00:00Z")
	e.quiere("el plan todavía no cambia", e.estadoDelPlan(), "activo")
	e.quiere("efectivo no va a la cola de pagos", len(e.pagos.Mensajes), 0)

	codigo, _ = e.pedir(e.cliente, http.MethodPost, "/planes/1/pago/confirmar", "")
	e.quiere("el cliente no confirma", codigo, http.StatusForbidden)
	e.quiere("el plan sigue igual", e.estadoDelPlan(), "activo")

	codigo, pago = e.pedir(e.vet, http.MethodPost, "/planes/1/pago/confirmar", "")
	e.quiere("el veterinario confirma sin comprobante", codigo, http.StatusOK)
	e.quiere("pago confirmado", pago["estado"], "aprobado")
	e.quiere("el plan queda pagado", e.estadoDelPlan(), "pagado")
	if !e.avisos.recibio("Ana Cliente", "pago_aprobado") {
		t.Fatal("el dueño tenía que recibir el aviso pago_aprobado")
	}

	codigo, _ = e.pedir(e.cliente, http.MethodPost, "/planes/1/pago", efectivo)
	e.quiere("pagado en efectivo no se vuelve a pagar en efectivo", codigo, http.StatusUnprocessableEntity)
	codigo, _ = e.pedir(e.cliente, http.MethodPost, "/planes/1/pago", `{"tarjeta":"4242424242424242"}`)
	e.quiere("ni con tarjeta", codigo, http.StatusUnprocessableEntity)
}

// Criterio 8: si nadie lo confirma en 2 horas, el pago en efectivo se vence
// y el plan queda libre para pagarse otra vez. El reloj se adelanta.
func TestCriterio8_EfectivoSeVenceALasDosHoras(t *testing.T) {
	e := nuevoEscenario(t)
	codigo, _ := e.pedir(e.cliente, http.MethodPost, "/planes/1/pago", efectivo)
	e.quiere("pagar en efectivo", codigo, http.StatusAccepted)

	codigo, _ = e.pedir(e.cliente, http.MethodPost, "/planes/1/pago", efectivo)
	e.quiere("mientras está por confirmar no se paga otra vez", codigo, http.StatusConflict)

	e.reloj = e.reloj.Add(nutricion.PlazoEfectivo - time.Second)
	e.quiere("un segundo antes sigue por confirmar", e.estadoDelPago(), "por_confirmar")

	e.reloj = e.reloj.Add(time.Second)
	e.quiere("a las 2 horas se vence", e.estadoDelPago(), "vencido")
	e.quiere("el plan sigue activo", e.estadoDelPlan(), "activo")

	codigo, _ = e.pedir(e.vet, http.MethodPost, "/planes/1/pago/confirmar", "")
	e.quiere("un pago vencido no se confirma", codigo, http.StatusConflict)
	e.quiere("y el plan no pasa a pagado", e.estadoDelPlan(), "activo")

	codigo, pago := e.pedir(e.cliente, http.MethodPost, "/planes/1/pago", efectivo)
	e.quiere("vencido: se puede pagar otra vez en efectivo", codigo, http.StatusAccepted)
	e.quiere("el pago nuevo", pago["estado"], "por_confirmar")

	e.reloj = e.reloj.Add(nutricion.PlazoEfectivo)
	codigo, pago = e.pedir(e.cliente, http.MethodPost, "/planes/1/pago", `{"tarjeta":"4242424242424242"}`)
	e.quiere("vencido otra vez: también con tarjeta", codigo, http.StatusAccepted)
	e.quiere("con tarjeta queda pendiente de pagos", pago["estado"], "pendiente")
}

// Criterio 9: si el veterinario cancela el plan con el pago en efectivo por
// confirmar, ese pago se anula; confirmarlo después responde 409 y el plan
// sigue cancelado.
func TestCriterio9_CancelarAnulaElPagoEnEfectivo(t *testing.T) {
	e := nuevoEscenario(t)
	codigo, _ := e.pedir(e.cliente, http.MethodPost, "/planes/1/pago", efectivo)
	e.quiere("pagar en efectivo", codigo, http.StatusAccepted)

	codigo, _ = e.pedir(e.vet, http.MethodPatch, "/planes/1", `{"estado":"cancelado"}`)
	e.quiere("cancelar el plan", codigo, http.StatusOK)
	e.quiere("el pago se anula", e.estadoDelPago(), "anulado")

	codigo, err := e.pedir(e.vet, http.MethodPost, "/planes/1/pago/confirmar", "")
	e.quiere("confirmar un pago anulado", codigo, http.StatusConflict)
	e.quiere("el motivo", err["codigo"], "pago_anulado")
	e.quiere("el plan sigue cancelado", e.estadoDelPlan(), "cancelado")
	if e.avisos.recibio("Ana Cliente", "pago_aprobado") {
		t.Fatal("un pago anulado no puede avisar que se aprobó")
	}
}

// Criterio 9, con tarjeta: si se cancela mientras pagos todavía no
// responde, el pago se anula; cuando llega «aprobado», no cambia nada.
func TestCriterio9_CancelarAnulaElPagoConTarjetaPendiente(t *testing.T) {
	e := nuevoEscenario(t)
	codigo, _ := e.pedir(e.cliente, http.MethodPost, "/planes/1/pago", `{"tarjeta":"4242424242424242"}`)
	e.quiere("pagar con tarjeta", codigo, http.StatusAccepted)

	codigo, _ = e.pedir(e.vet, http.MethodPatch, "/planes/1", `{"estado":"cancelado"}`)
	e.quiere("cancelar el plan", codigo, http.StatusOK)
	e.quiere("el pago se anula", e.estadoDelPago(), "anulado")

	// Llega tarde la respuesta de pagos, por la cola: «aprobado».
	clave := e.pagos.Mensajes[0].Clave
	cuerpo, _ := json.Marshal(nutricion.CobroResuelto{Clave: clave, PlanID: 1, Estado: "aprobado", MontoCobrado: 2500})
	if err := AtenderCobros(e.servicio)(t.Context(), cuerpo); err != nil {
		t.Fatalf("la respuesta de pagos no debía fallar: %v", err)
	}
	e.quiere("el pago sigue anulado", e.estadoDelPago(), "anulado")
	e.quiere("el plan sigue cancelado", e.estadoDelPlan(), "cancelado")
	if e.avisos.recibio("Ana Cliente", "pago_aprobado") {
		t.Fatal("un pago anulado no puede avisar que se aprobó")
	}
}
