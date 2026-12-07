package almacen

import (
	"gorm.io/gorm"

	"mesa-ayuda/internal/nutricion"
)

// Reportes: las consultas de los reportes de GraphQL. Solo leen tablas de
// la API (planes, solicitudes_pago, eventos); nunca las de pagos.
type Reportes struct{ DB *gorm.DB }

var _ nutricion.RepositorioReportes = (*Reportes)(nil)

func (a *Reportes) PlanesPorEstado() ([]nutricion.Conteo, error) {
	lista := []nutricion.Conteo{}
	err := a.DB.Raw(`SELECT estado, count(*) AS cantidad
		FROM plan_nutricionals GROUP BY estado ORDER BY estado`).Scan(&lista).Error
	return lista, err
}

func (a *Reportes) VentasPorEstado() ([]nutricion.Venta, error) {
	lista := []nutricion.Venta{}
	// Por medio y estado: el reporte distingue tarjeta, DeUna y efectivo.
	err := a.DB.Raw(`SELECT coalesce(medio, 'tarjeta') AS medio, estado, count(*) AS cantidad,
		coalesce(sum(monto_cobrado), 0) AS monto_cobrado
		FROM solicitudes_pago GROUP BY 1, estado ORDER BY 1, estado`).Scan(&lista).Error
	return lista, err
}

func (a *Reportes) Embudo() ([]nutricion.FilaEmbudo, error) {
	lista := []nutricion.FilaEmbudo{}
	err := a.DB.Raw(`SELECT origen,
		count(*) AS llegaron,
		count(registro_en) AS registrados,
		count(operacion_en) AS con_cupon
		FROM eventos GROUP BY origen ORDER BY llegaron DESC, origen`).Scan(&lista).Error
	return lista, err
}
