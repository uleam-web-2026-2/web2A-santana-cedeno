package nutricion

import (
	"errors"
	"time"
)

// Hito 3 · El pago. La API no cobra: pide el cobro al microservicio de
// pagos por la cola (la tabla cola.mensajes) y sigue atendiendo. Lo que
// guarda es la solicitud: qué pidió, con qué clave y en qué quedó.

// PrecioPlan, en centavos: un plan nutricional cuesta 25,00.
const PrecioPlan = 2500

// Los estados de una solicitud de pago, como los ve el cliente.
const (
	PagoPendiente = "pendiente" // en la cola, o pagos no ha respondido
	PagoAprobado  = "aprobado"
	PagoRechazado = "rechazado"
)

var (
	ErrPagoEnCurso = errors.New("el plan ya tiene un pago pendiente o aprobado")
	ErrSinPagos    = errors.New("el plan todavía no tiene pagos")
	ErrSinCobros   = errors.New("los pagos no están conectados")
)

// SolicitudPago es lo que la API recuerda de cada cobro que pidió.
// Su tabla (solicitudes_pago) es de la API: pagos nunca la lee.
type SolicitudPago struct {
	ID           uint
	PlanID       uint   `gorm:"index"`
	Clave        string `gorm:"uniqueIndex"` // la clave de idempotencia
	Monto        int    // centavos, antes del cupón
	Cupon        string
	Estado       string    // pendiente, aprobado o rechazado
	MontoCobrado int       // centavos, lo que respondió pagos
	Motivo       string    // si se rechazó, por qué
	CreadaEn     time.Time `gorm:"autoCreateTime"`
}

func (SolicitudPago) TableName() string { return "solicitudes_pago" }

// PedidoCobro es el mensaje «cobro_pedido»: lo publica la API y lo
// consume pagos. Sus campos son los de la hoja del hito, ni más ni menos.
type PedidoCobro struct {
	Clave   string `json:"clave"`
	PlanID  uint   `json:"plan_id"`
	Monto   int    `json:"monto"` // centavos
	Cupon   string `json:"cupon"`
	Tarjeta string `json:"tarjeta"`
}

// CobroResuelto es el mensaje «cobro_resuelto»: lo publica pagos y lo
// consume la API.
type CobroResuelto struct {
	Clave        string `json:"clave"`
	PlanID       uint   `json:"plan_id"`
	Estado       string `json:"estado"` // aprobado o rechazado
	MontoCobrado int    `json:"monto_cobrado"`
	Motivo       string `json:"motivo"`
}

// Los nombres de los dos mensajes, como en la hoja.
const (
	TemaCobroPedido   = "cobro_pedido"
	TemaCobroResuelto = "cobro_resuelto"
)

// RepositorioPagos es lo que el servicio necesita para pagar.
type RepositorioPagos interface {
	// PedirCobro guarda la solicitud y deja el mensaje en la cola en una
	// sola transacción: las dos cosas quedan, o ninguna.
	PedirCobro(s *SolicitudPago, m PedidoCobro) error
	// UltimaSolicitud devuelve la solicitud más reciente del plan, o ErrSinPagos.
	UltimaSolicitud(planID uint) (SolicitudPago, error)
	// ResolverSolicitud anota la respuesta de pagos, pero solo si la
	// solicitud seguía pendiente. Devuelve la solicitud y si cambió.
	ResolverSolicitud(r CobroResuelto) (SolicitudPago, bool, error)
}

// Embudo anota en la tabla de eventos que la persona completó la operación
// principal (pagar su plan) con el cupón de la red social.
type Embudo interface {
	OperacionConCupon(usuario string, cuando time.Time) error
}
