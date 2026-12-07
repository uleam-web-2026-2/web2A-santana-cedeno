package transporte

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"mesa-ayuda/internal/nutricion"
)

// El cambio del cliente: pagar con DeUna (criterios 1 a 7). Usa el mismo
// escenario que criterios_test.go: Ana Cliente con el plan 1 activo, los
// repositorios en memoria y el reloj que la prueba adelanta.

const deuna = `{"medio":"deuna"}`

// Criterio 2 (y el 1 y el 3 por el camino): pagar con DeUna responde con
// una referencia y deja el pago por confirmar sin tocar el plan. Solo el
// veterinario confirma, y con el número de comprobante; otro rol recibe
// 403. Al confirmarse, el plan queda pagado y llega el aviso.
func TestCriterio2_SoloElVeterinarioConfirmaConComprobante(t *testing.T) {
	e := nuevoEscenario(t)

	codigo, pago := e.pedir(e.cliente, http.MethodPost, "/planes/1/pago", deuna)
	e.quiere("pagar con DeUna", codigo, http.StatusAccepted)
	e.quiere("medio", pago["medio"], "deuna")
	e.quiere("estado del pago", pago["estado"], "por_confirmar")
	if ref, _ := pago["referencia"].(string); !strings.HasPrefix(ref, "NM-1-") {
		t.Fatalf("la respuesta tenía que traer la referencia del pago: %v", pago)
	}
	e.quiere("vence a las 24 horas", pago["vence_en"], "2026-12-08T10:00:00Z")
	e.quiere("el plan todavía no cambia", e.estadoDelPlan(), "activo")

	codigo, _ = e.pedir(e.cliente, http.MethodPost, "/planes/1/pago/confirmar", `{"comprobante":"0012345678"}`)
	e.quiere("el cliente no confirma, aunque traiga comprobante", codigo, http.StatusForbidden)

	codigo, _ = e.pedir(e.vet, http.MethodPost, "/planes/1/pago/confirmar", "")
	e.quiere("DeUna sin comprobante no se confirma", codigo, http.StatusUnprocessableEntity)
	codigo, _ = e.pedir(e.vet, http.MethodPost, "/planes/1/pago/confirmar", `{"comprobante":"   "}`)
	e.quiere("ni con el comprobante en blanco", codigo, http.StatusUnprocessableEntity)
	e.quiere("sigue por confirmar", e.estadoDelPago(), "por_confirmar")
	e.quiere("y el plan sigue activo", e.estadoDelPlan(), "activo")

	codigo, pago = e.pedir(e.vet, http.MethodPost, "/planes/1/pago/confirmar", `{"comprobante":"0012345678"}`)
	e.quiere("el veterinario confirma con el comprobante", codigo, http.StatusOK)
	e.quiere("pago confirmado", pago["estado"], "aprobado")
	e.quiere("comprobante anotado", pago["comprobante"], "0012345678")
	e.quiere("el plan queda pagado, igual que con tarjeta", e.estadoDelPlan(), "pagado")
	if !e.avisos.recibio("Ana Cliente", "pago_aprobado") {
		t.Fatal("el dueño tenía que recibir el aviso pago_aprobado")
	}
}

// Criterio 4: un plan ya pagado, por cualquier medio, no se vuelve a pagar.
func TestCriterio4_PagadoNoSeVuelveAPagar(t *testing.T) {
	pagarOtraVez := func(e *escenario, por string) {
		t.Helper()
		for medio, cuerpo := range map[string]string{
			"deuna": deuna, "efectivo": efectivo, "tarjeta": `{"tarjeta":"4242424242424242"}`,
		} {
			codigo, _ := e.pedir(e.cliente, http.MethodPost, "/planes/1/pago", cuerpo)
			e.quiere("pagado con "+por+", otra vez con "+medio, codigo, http.StatusUnprocessableEntity)
		}
		e.quiere("el plan sigue pagado", e.estadoDelPlan(), "pagado")
	}

	t.Run("pagado con DeUna", func(t *testing.T) {
		e := nuevoEscenario(t)
		e.pedir(e.cliente, http.MethodPost, "/planes/1/pago", deuna)
		codigo, _ := e.pedir(e.vet, http.MethodPost, "/planes/1/pago/confirmar", `{"comprobante":"0099"}`)
		e.quiere("confirmar", codigo, http.StatusOK)
		pagarOtraVez(e, "DeUna")
	})

	t.Run("pagado con tarjeta", func(t *testing.T) {
		e := nuevoEscenario(t)
		e.pedir(e.cliente, http.MethodPost, "/planes/1/pago", `{"tarjeta":"4242424242424242"}`)
		cuerpo, _ := json.Marshal(nutricion.CobroResuelto{Clave: e.pagos.Mensajes[0].Clave, PlanID: 1,
			Estado: "aprobado", MontoCobrado: 2500})
		if err := AtenderCobros(e.servicio)(t.Context(), cuerpo); err != nil {
			t.Fatal(err)
		}
		pagarOtraVez(e, "tarjeta")
	})
}

// Criterio 5: si pasan 24 horas sin confirmar, el pago DeUna se vence. El
// reloj se adelanta: la prueba no espera 24 horas. Y el criterio 6: vencido,
// el plan queda libre para pagarse otra vez, con DeUna o con tarjeta.
func TestCriterio5_DeUnaSeVenceALas24Horas(t *testing.T) {
	e := nuevoEscenario(t)
	_, primero := e.pedir(e.cliente, http.MethodPost, "/planes/1/pago", deuna)

	codigo, _ := e.pedir(e.cliente, http.MethodPost, "/planes/1/pago", deuna)
	e.quiere("mientras está por confirmar no se paga otra vez", codigo, http.StatusConflict)

	e.reloj = e.reloj.Add(nutricion.PlazoDeUna - time.Second)
	e.quiere("un segundo antes sigue por confirmar", e.estadoDelPago(), "por_confirmar")

	e.reloj = e.reloj.Add(time.Second)
	e.quiere("a las 24 horas se vence", e.estadoDelPago(), "vencido")
	e.quiere("el plan sigue activo", e.estadoDelPlan(), "activo")

	codigo, falla := e.pedir(e.vet, http.MethodPost, "/planes/1/pago/confirmar", `{"comprobante":"0012345678"}`)
	e.quiere("un pago vencido no se confirma", codigo, http.StatusConflict)
	e.quiere("el motivo", falla["codigo"], "pago_vencido")
	e.quiere("y el plan no pasa a pagado", e.estadoDelPlan(), "activo")

	// Criterio 6: libre otra vez, con DeUna (y una referencia nueva)...
	codigo, segundo := e.pedir(e.cliente, http.MethodPost, "/planes/1/pago", deuna)
	e.quiere("vencido: se paga otra vez con DeUna", codigo, http.StatusAccepted)
	if segundo["referencia"] == primero["referencia"] {
		t.Fatalf("cada pago DeUna lleva su propia referencia: %v", segundo["referencia"])
	}
	// ... o con tarjeta, después de que ese también se venza.
	e.reloj = e.reloj.Add(nutricion.PlazoDeUna)
	codigo, pago := e.pedir(e.cliente, http.MethodPost, "/planes/1/pago", `{"tarjeta":"4242424242424242"}`)
	e.quiere("vencido: se paga otra vez con tarjeta", codigo, http.StatusAccepted)
	e.quiere("con tarjeta queda pendiente de pagos", pago["estado"], "pendiente")
}
