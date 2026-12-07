package transporte

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"

	"mesa-ayuda/internal/nutricion"
	"mesa-ayuda/internal/respuesta"
	"mesa-ayuda/internal/sesion"
)

// RutasDePago agrega las dos rutas del pago. Las dos piden sesión; que el
// plan sea de quien paga lo revisa el servicio.
func (m *Manejador) RutasDePago(r chi.Router, tokens *sesion.Tokens) {
	conSesion := r.With(sesion.Guardia(tokens))
	conSesion.Post("/planes/{id}/pago", m.pagar)
	conSesion.Get("/planes/{id}/pago", m.verPago)
	// El veterinario confirma el pago por confirmar (el efectivo). La regla
	// de quién puede está en el servicio: otro rol recibe 403.
	conSesion.Post("/planes/{id}/pago/confirmar", m.confirmarPago)
}

func (m *Manejador) confirmarPago(w http.ResponseWriter, r *http.Request) {
	id, ok := leerID(r)
	if !ok {
		idInvalido(w)
		return
	}
	// En efectivo no hay comprobante: el cuerpo vacío también vale.
	var pedido ConfirmarPeticion
	if err := json.NewDecoder(r.Body).Decode(&pedido); err != nil && !errors.Is(err, io.EOF) {
		respuesta.Error(w, http.StatusBadRequest, "json_invalido", "El cuerpo no es JSON válido.")
		return
	}
	sol, err := m.Servicio.ConfirmarPago(quien(r), id, pedido.Comprobante)
	if err != nil {
		responderError(w, err)
		return
	}
	respuesta.Exito(w, http.StatusOK, nuevoPago(sol))
}

func (m *Manejador) pagar(w http.ResponseWriter, r *http.Request) {
	id, ok := leerID(r)
	if !ok {
		idInvalido(w)
		return
	}
	var pedido PagoPeticion
	if !leerJSON(w, r, &pedido) {
		return
	}
	var sol nutricion.SolicitudPago
	var err error
	switch pedido.Medio {
	case "", nutricion.MedioTarjeta:
		sol, err = m.Servicio.Pagar(quien(r), id, pedido.Tarjeta, pedido.Cupon)
	case nutricion.MedioEfectivo:
		// En el local: queda por confirmar, y el plan todavía no cambia.
		sol, err = m.Servicio.PagarEnEfectivo(quien(r), id)
	case nutricion.MedioDeUna:
		// Responde con la referencia para la transferencia; queda por confirmar.
		sol, err = m.Servicio.PagarConDeUna(quien(r), id)
	default:
		respuesta.Error(w, http.StatusUnprocessableEntity, "datos_invalidos",
			"El medio de pago es «tarjeta», «deuna» o «efectivo».")
		return
	}
	if err != nil {
		responderError(w, err)
		return
	}
	// 202: recibido, todavía no cobrado. El resultado llega por WebSocket.
	respuesta.Exito(w, http.StatusAccepted, nuevoPago(sol))
}

func (m *Manejador) verPago(w http.ResponseWriter, r *http.Request) {
	id, ok := leerID(r)
	if !ok {
		idInvalido(w)
		return
	}
	sol, err := m.Servicio.VerPago(quien(r), id)
	if errors.Is(err, nutricion.ErrSinPagos) {
		// Todavía no pagó: no es un error, es «sin pago». El cliente muestra el formulario.
		respuesta.Exito(w, http.StatusOK, nil)
		return
	}
	if err != nil {
		responderError(w, err)
		return
	}
	respuesta.Exito(w, http.StatusOK, nuevoPago(sol))
}

// AtenderCobros es la otra puerta de entrada: la cola. Recibe el mensaje
// «cobro_resuelto» y se lo pasa al servicio, igual que un manejador.
func AtenderCobros(s *nutricion.ServicioPlanes) func(context.Context, []byte) error {
	return func(_ context.Context, cuerpo []byte) error {
		var m nutricion.CobroResuelto
		if err := json.Unmarshal(cuerpo, &m); err != nil {
			slog.Warn("cobro_resuelto descartado", "motivo", "JSON roto")
			return nil // un mensaje roto no se arregla reintentando: se descarta
		}
		err := s.ResolverPago(m)
		if errors.Is(err, nutricion.ErrSinPagos) || errors.Is(err, nutricion.ErrDatosInvalidos) ||
			errors.Is(err, nutricion.ErrPlanNoEncontrado) {
			slog.Warn("cobro_resuelto descartado", "clave", m.Clave, "motivo", err.Error())
			return nil // tampoco este: no es de una solicitud nuestra
		}
		if err == nil {
			slog.Info("cobro_resuelto", "clave", m.Clave, "plan", m.PlanID, "estado", m.Estado)
		}
		return err // otro error (la base): se reintenta
	}
}
