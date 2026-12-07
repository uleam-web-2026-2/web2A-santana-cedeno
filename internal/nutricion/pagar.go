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
	if ultima, err := s.sePuedePagar(q, id); err != nil {
		return ultima, err
	}
	sol := SolicitudPago{
		PlanID: id,
		Clave:  rand.Text(), // la clave de idempotencia: única por pago
		Monto:  PrecioPlan,
		Cupon:  strings.ToUpper(strings.TrimSpace(cupon)),
		Estado: PagoPendiente,
		Medio:  MedioTarjeta,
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
	return s.ultimoPago(id)
}

// sePuedePagar revisa lo que vale para cualquier medio: paga el dueño, el
// plan está activo (uno pagado ya no) y no hay otro pago en curso. Si hay
// uno en curso, lo devuelve junto con ErrPagoEnCurso.
func (s *ServicioPlanes) sePuedePagar(q Quien, id uint) (SolicitudPago, error) {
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
	// Un pago a la vez: si ya hay uno pendiente, por confirmar o aprobado,
	// no se pide otro. Uno rechazado, vencido o anulado deja el plan libre.
	ultima, err := s.ultimoPago(id)
	if err == nil && !libre(ultima.Estado) {
		return ultima, ErrPagoEnCurso
	}
	if err != nil && !errors.Is(err, ErrSinPagos) {
		return SolicitudPago{}, err
	}
	return SolicitudPago{}, nil
}

// RelojCon cambia la hora del servicio. Solo las pruebas lo usan, para
// adelantar el reloj y ver vencerse un pago sin esperar 2 horas.
func (s *ServicioPlanes) RelojCon(ahora func() time.Time) { s.ahora = ahora }

func (s *ServicioPlanes) hora() time.Time {
	if s.ahora != nil {
		return s.ahora()
	}
	return time.Now()
}

// ultimoPago es la última solicitud del plan, ya con su vencimiento: si
// estaba por confirmar y pasó su hora, queda vencida (y así se guarda).
func (s *ServicioPlanes) ultimoPago(id uint) (SolicitudPago, error) {
	sol, err := s.pagos.UltimaSolicitud(id)
	if err != nil || sol.Estado != PagoPorConfirmar || sol.VenceEn == nil || s.hora().Before(*sol.VenceEn) {
		return sol, err
	}
	sol.Estado = PagoVencido
	sol.Motivo = "nadie lo confirmó a tiempo"
	if _, err := s.pagos.CambiarSolicitud(sol, PagoPorConfirmar); err != nil {
		return SolicitudPago{}, err
	}
	return s.pagos.UltimaSolicitud(id)
}

// PagarEnEfectivo: la persona dice que paga en el local. No pasa por la
// cola ni por pagos: la solicitud queda por confirmar, con 2 horas para que
// el veterinario la confirme. El plan no cambia de estado todavía.
func (s *ServicioPlanes) PagarEnEfectivo(q Quien, id uint) (SolicitudPago, error) {
	return s.pagarPorConfirmar(q, id, MedioEfectivo, PlazoEfectivo)
}

// PagarConDeUna: la API responde con una referencia única; la persona
// transfiere desde su celular con esa referencia y el veterinario confirma
// con el número de comprobante. Queda por confirmar 24 horas y el plan no
// cambia de estado todavía. Es simulado: no hay conexión con el banco.
func (s *ServicioPlanes) PagarConDeUna(q Quien, id uint) (SolicitudPago, error) {
	return s.pagarPorConfirmar(q, id, MedioDeUna, PlazoDeUna)
}

// pagarPorConfirmar: lo común del efectivo y DeUna. No pasa por la cola ni
// por pagos: la solicitud queda por confirmar hasta que vence.
func (s *ServicioPlanes) pagarPorConfirmar(q Quien, id uint, medio string, plazo time.Duration) (SolicitudPago, error) {
	if s.pagos == nil {
		return SolicitudPago{}, ErrSinCobros
	}
	if ultima, err := s.sePuedePagar(q, id); err != nil {
		return ultima, err
	}
	vence := s.hora().Add(plazo)
	sol := SolicitudPago{
		PlanID:  id,
		Clave:   rand.Text(),
		Monto:   PrecioPlan,
		Estado:  PagoPorConfirmar,
		Medio:   medio,
		VenceEn: &vence,
	}
	if medio == MedioDeUna {
		// Corta para escribirla en el celular y única: el número del plan y
		// 12 caracteres al azar (60 bits), distintos en cada pago.
		sol.Referencia = fmt.Sprintf("NM-%d-%s", id, rand.Text()[:12])
	}
	if err := s.pagos.GuardarSolicitud(&sol); err != nil {
		return SolicitudPago{}, err
	}
	return sol, nil
}

// ConfirmarPago: el veterinario confirma el pago por confirmar del plan:
// DeUna con el número de comprobante; en efectivo no hay comprobante. El plan pasa a pagado, igual que con
// tarjeta, y el dueño recibe el aviso. Si el pago ya no vale (se anuló al
// cancelar el plan, o se venció), no se confirma y el plan no cambia.
func (s *ServicioPlanes) ConfirmarPago(q Quien, id uint, comprobante string) (SolicitudPago, error) {
	if s.pagos == nil {
		return SolicitudPago{}, ErrSinCobros
	}
	if !q.Administra {
		return SolicitudPago{}, fmt.Errorf("%w: solo el veterinario confirma un pago", ErrSinPermiso)
	}
	plan, err := s.Repositorio.Obtener(id)
	if err != nil {
		return SolicitudPago{}, err
	}
	sol, err := s.ultimoPago(id)
	if errors.Is(err, ErrSinPagos) {
		return SolicitudPago{}, ErrNadaPorConfirmar
	}
	if err != nil {
		return SolicitudPago{}, err
	}
	if err := yaNoVale(sol); err != nil {
		return sol, err
	}
	comprobante = strings.TrimSpace(comprobante)
	if sol.Medio == MedioDeUna && comprobante == "" {
		return sol, fmt.Errorf("%w: el pago DeUna se confirma con el número de comprobante", ErrDatosInvalidos)
	}
	sol.Estado = PagoAprobado
	sol.MontoCobrado = sol.Monto
	sol.Comprobante = comprobante
	cambio, err := s.pagos.CambiarSolicitud(sol, PagoPorConfirmar)
	if err != nil {
		return SolicitudPago{}, err
	}
	if !cambio {
		// Alguien lo cambió mientras tanto (otra confirmación, o se canceló).
		if sol, err = s.pagos.UltimaSolicitud(id); err == nil {
			err = yaNoVale(sol)
		}
		if err == nil {
			err = ErrNadaPorConfirmar
		}
		return sol, err
	}
	if PuedePasar(plan.Estado, EstadoPagado) {
		plan.Estado = EstadoPagado
		if err := s.Repositorio.Guardar(plan); err != nil {
			return SolicitudPago{}, err
		}
	}
	if s.avisos != nil {
		s.avisos.Enviar(plan.Dueno, Aviso{Tipo: "pago_" + PagoAprobado, ID: plan.ID, Estado: plan.Estado})
	}
	return sol, nil
}

// yaNoVale explica por qué un pago no se puede confirmar (nil si se puede).
func yaNoVale(sol SolicitudPago) error {
	switch sol.Estado {
	case PagoPorConfirmar:
		return nil
	case PagoAnulado:
		return ErrPagoAnulado
	case PagoVencido:
		return ErrPagoVencido
	default:
		return ErrNadaPorConfirmar
	}
}

// anularPagoEnCurso: al cancelar el plan, el pago que esperaba respuesta
// (por confirmar, o pendiente de pagos) ya no vale. Si después llega la
// confirmación o la respuesta de pagos, no encuentra nada que cambiar.
func (s *ServicioPlanes) anularPagoEnCurso(id uint) error {
	if s.pagos == nil {
		return nil
	}
	sol, err := s.ultimoPago(id)
	if errors.Is(err, ErrSinPagos) {
		return nil
	}
	if err != nil {
		return err
	}
	if sol.Estado != PagoPorConfirmar && sol.Estado != PagoPendiente {
		return nil
	}
	de := sol.Estado
	sol.Estado = PagoAnulado
	sol.Motivo = "el plan se canceló"
	_, err = s.pagos.CambiarSolicitud(sol, de)
	return err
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
