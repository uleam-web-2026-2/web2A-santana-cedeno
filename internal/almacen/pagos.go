package almacen

import (
	"encoding/json"

	"gorm.io/gorm"

	"mesa-ayuda/internal/nutricion"
)

// Pagos guarda las solicitudes de pago de la API y deja los mensajes en
// la cola. Nunca toca las tablas del microservicio de pagos (cobros, cupones).
type Pagos struct {
	DB *gorm.DB
}

var _ nutricion.RepositorioPagos = (*Pagos)(nil)

// PedirCobro: la solicitud y el mensaje, en la misma transacción. Si la
// segunda escritura falla, la primera se deshace: no queda una solicitud
// pendiente que nadie va a cobrar. Esta es la línea que responde «¿dónde
// deja la API el mensaje de cobro?»: un INSERT en cola.mensajes, no HTTP.
func (a *Pagos) PedirCobro(s *nutricion.SolicitudPago, m nutricion.PedidoCobro) error {
	cuerpo, err := json.Marshal(m)
	if err != nil {
		return err
	}
	return a.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(s).Error; err != nil {
			return err
		}
		return tx.Exec("INSERT INTO cola.mensajes (tema, cuerpo) VALUES (?, ?)",
			nutricion.TemaCobroPedido, string(cuerpo)).Error
	})
}

// GuardarSolicitud: el pago en efectivo no deja mensaje en la cola (no lo
// cobra pagos): solo la solicitud, por confirmar.
func (a *Pagos) GuardarSolicitud(s *nutricion.SolicitudPago) error {
	return a.DB.Create(s).Error
}

// CambiarSolicitud: el mismo truco que ResolverSolicitud. El WHERE con el
// estado anterior hace que, si dos personas confirman (o una confirma y
// otra cancela) a la vez, solo una de las dos cambie la fila.
func (a *Pagos) CambiarSolicitud(s nutricion.SolicitudPago, de string) (bool, error) {
	res := a.DB.Model(&nutricion.SolicitudPago{}).
		Where("id = ? AND estado = ?", s.ID, de).
		Updates(map[string]any{"estado": s.Estado, "comprobante": s.Comprobante,
			"monto_cobrado": s.MontoCobrado, "motivo": s.Motivo})
	return res.RowsAffected == 1, res.Error
}

func (a *Pagos) UltimaSolicitud(planID uint) (nutricion.SolicitudPago, error) {
	var s nutricion.SolicitudPago
	res := a.DB.Where("plan_id = ?", planID).Order("id desc").Limit(1).Find(&s)
	if res.Error == nil && res.RowsAffected == 0 {
		return s, nutricion.ErrSinPagos
	}
	return s, res.Error
}

// ResolverSolicitud cambia la solicitud solo si seguía pendiente: el
// WHERE con el estado hace que un mensaje repetido no cambie nada.
func (a *Pagos) ResolverSolicitud(r nutricion.CobroResuelto) (nutricion.SolicitudPago, bool, error) {
	res := a.DB.Model(&nutricion.SolicitudPago{}).
		Where("clave = ? AND estado = ?", r.Clave, nutricion.PagoPendiente).
		Updates(map[string]any{"estado": r.Estado, "monto_cobrado": r.MontoCobrado, "motivo": r.Motivo})
	if res.Error != nil {
		return nutricion.SolicitudPago{}, false, res.Error
	}
	var s nutricion.SolicitudPago
	buscada := a.DB.Where("clave = ?", r.Clave).Limit(1).Find(&s)
	if buscada.Error == nil && buscada.RowsAffected == 0 {
		return s, false, nutricion.ErrSinPagos
	}
	return s, res.RowsAffected == 1, buscada.Error
}
