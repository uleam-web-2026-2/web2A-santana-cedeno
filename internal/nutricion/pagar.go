package nutricion

import (
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"
)

// CobrarCon conecta el repositorio de pagos, como AvisarCon los avisos.
func (s *ServicioPlanes) CobrarCon(p RepositorioPagos) { s.pagos = p }

// EmbudoCon conecta la tabla de eventos del embudo de la red social.
func (s *ServicioPlanes) EmbudoCon(e Embudo) { s.embudo = e }

// Pagar pide el cobro de un plan y responde enseguida, sin esperar a
// pagos: la solicitud queda pendiente y el mensaje, en la cola.
func (s *ServicioPlanes) Pagar(q Quien, id uint, tarjeta, cupon string) (SolicitudPago, error) {
	if s.pagos == nil {
		return SolicitudPago{}, ErrSinCobros
	}
	tarjeta = strings.ReplaceAll(tarjeta, " ", "")
	if len(tarjeta) != 16 || strings.Trim(tarjeta, "0123456789") != "" {
		return SolicitudPago{}, fmt.Errorf("%w: la tarjeta tiene 16 dígitos", ErrDatosInvalidos)
	}
	plan, err := s.Repositorio.Obtener(id)
	if err != nil {
		return SolicitudPago{}, err
	}
	// Paga el dueño del plan, nadie más (ni el veterinario).
	if plan.Dueno != q.Nombre {
		return SolicitudPago{}, ErrNoEsSuyo
	}
	if !PuedePasar(plan.Estado, EstadoPagado) {
		return SolicitudPago{}, fmt.Errorf("%w: un plan %s no se puede pagar (primero el veterinario lo activa)",
			ErrTransicionNoPermitida, plan.Estado)
	}
	// Un pago a la vez: si ya hay uno pendiente o aprobado, no se pide otro.
	ultima, err := s.pagos.UltimaSolicitud(id)
	if err == nil && ultima.Estado != PagoRechazado {
		return ultima, ErrPagoEnCurso
	}
	if err != nil && !errors.Is(err, ErrSinPagos) {
		return SolicitudPago{}, err
	}
	sol := SolicitudPago{
		PlanID: id,
		Clave:  rand.Text(), // la clave de idempotencia: única por pago
		Monto:  PrecioPlan,
		Cupon:  strings.ToUpper(strings.TrimSpace(cupon)),
		Estado: PagoPendiente,
	}
	msj := PedidoCobro{Clave: sol.Clave, PlanID: id, Monto: sol.Monto, Cupon: sol.Cupon, Tarjeta: tarjeta}
	if err := s.pagos.PedirCobro(&sol, msj); err != nil {
		return SolicitudPago{}, err
	}
	return sol, nil
}

// VerPago devuelve la última solicitud de pago de un plan que puede ver.
func (s *ServicioPlanes) VerPago(q Quien, id uint) (SolicitudPago, error) {
	if s.pagos == nil {
		return SolicitudPago{}, ErrSinCobros
	}
	if _, err := s.VerPara(q, id); err != nil {
		return SolicitudPago{}, err
	}
	return s.pagos.UltimaSolicitud(id)
}

// ResolverPago atiende el mensaje «cobro_resuelto». Si llega dos veces,
// la segunda no cambia nada ni vuelve a avisar.
func (s *ServicioPlanes) ResolverPago(r CobroResuelto) error {
	if s.pagos == nil {
		return ErrSinCobros
	}
	if r.Estado != PagoAprobado && r.Estado != PagoRechazado {
		return fmt.Errorf("%w: estado de pago desconocido: %q", ErrDatosInvalidos, r.Estado)
	}
	sol, cambio, err := s.pagos.ResolverSolicitud(r)
	if err != nil {
		return err
	}
	plan, err := s.Repositorio.Obtener(sol.PlanID)
	if err != nil {
		return err
	}
	// Aprobado: el plan pasa a pagado, respetando la máquina de estados.
	// Se revisa aunque la solicitud ya estuviera resuelta: si la vez
	// anterior se cayó entre las dos escrituras, esta la completa.
	if sol.Estado == PagoAprobado && plan.Estado != EstadoPagado && PuedePasar(plan.Estado, EstadoPagado) {
		plan.Estado = EstadoPagado
		if err := s.Repositorio.Guardar(plan); err != nil {
			return err
		}
	}
	if !cambio {
		return nil
	}
	if sol.Estado == PagoAprobado && sol.Cupon != "" && s.embudo != nil {
		// El embudo: la persona completó la operación con el cupón.
		if err := s.embudo.OperacionConCupon(plan.Dueno, time.Now()); err != nil {
			slog.Warn("embudo", "usuario", plan.Dueno, "error", err.Error())
		}
	}
	if s.avisos != nil {
		s.avisos.Enviar(plan.Dueno, Aviso{Tipo: "pago_" + sol.Estado, ID: plan.ID, Estado: plan.Estado})
	}
	return nil
}
