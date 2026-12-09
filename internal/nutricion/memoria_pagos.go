package nutricion

import "sync"

// MemoriaPagos es el repositorio de pagos en memoria, como los de
// memoria.go: para las pruebas, sin base de datos ni cola. Los mensajes
// «cobro_pedido» quedan en Mensajes, en vez de en cola.mensajes.
type MemoriaPagos struct {
	mu          sync.Mutex
	solicitudes []SolicitudPago
	Mensajes    []PedidoCobro
}

var _ RepositorioPagos = (*MemoriaPagos)(nil)

func NuevaMemoriaPagos() *MemoriaPagos { return &MemoriaPagos{} }

func (m *MemoriaPagos) PedirCobro(s *SolicitudPago, msj PedidoCobro) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.agregar(s)
	m.Mensajes = append(m.Mensajes, msj)
	return nil
}

func (m *MemoriaPagos) GuardarSolicitud(s *SolicitudPago) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.agregar(s)
	return nil
}

func (m *MemoriaPagos) agregar(s *SolicitudPago) {
	s.ID = uint(len(m.solicitudes) + 1)
	m.solicitudes = append(m.solicitudes, *s)
}

func (m *MemoriaPagos) UltimaSolicitud(planID uint) (SolicitudPago, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := len(m.solicitudes) - 1; i >= 0; i-- {
		if m.solicitudes[i].PlanID == planID {
			return m.solicitudes[i], nil
		}
	}
	return SolicitudPago{}, ErrSinPagos
}

func (m *MemoriaPagos) ResolverSolicitud(r CobroResuelto) (SolicitudPago, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.solicitudes {
		s := &m.solicitudes[i]
		if s.Clave != r.Clave {
			continue
		}
		if s.Estado != PagoPendiente {
			return *s, false, nil
		}
		s.Estado, s.MontoCobrado, s.Motivo = r.Estado, r.MontoCobrado, r.Motivo
		return *s, true, nil
	}
	return SolicitudPago{}, false, ErrSinPagos
}

func (m *MemoriaPagos) CambiarSolicitud(s SolicitudPago, de string) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.solicitudes {
		x := &m.solicitudes[i]
		if x.ID != s.ID {
			continue
		}
		if x.Estado != de {
			return false, nil
		}
		x.Estado, x.Comprobante, x.MontoCobrado, x.Motivo = s.Estado, s.Comprobante, s.MontoCobrado, s.Motivo
		return true, nil
	}
	return false, ErrSinPagos
}
