package nutricion

import "fmt"

// Los reportes del negocio (se consultan por GraphQL). Solo el veterinario
// los ve: la regla está aquí, no en el resolvedor.

type Conteo struct {
	Estado   string
	Cantidad int
}

type Venta struct {
	Medio        string // tarjeta, deuna o efectivo
	Estado       string
	Cantidad     int
	MontoCobrado int // centavos
}

type FilaEmbudo struct {
	Origen      string
	Llegaron    int
	Registrados int
	ConCupon    int
}

// RepositorioReportes hace las consultas de los reportes, con SQL
// parametrizado, solo sobre las tablas de la API.
type RepositorioReportes interface {
	PlanesPorEstado() ([]Conteo, error)
	VentasPorEstado() ([]Venta, error)
	Embudo() ([]FilaEmbudo, error)
}

type ServicioReportes struct {
	repo RepositorioReportes
}

func NuevoServicioReportes(r RepositorioReportes) *ServicioReportes {
	return &ServicioReportes{repo: r}
}

func soloQuienAdministra(q Quien) error {
	if !q.Administra {
		return fmt.Errorf("%w: los reportes son del veterinario", ErrSinPermiso)
	}
	return nil
}

func (s *ServicioReportes) PlanesPorEstado(q Quien) ([]Conteo, error) {
	if err := soloQuienAdministra(q); err != nil {
		return nil, err
	}
	return s.repo.PlanesPorEstado()
}

func (s *ServicioReportes) VentasPorEstado(q Quien) ([]Venta, error) {
	if err := soloQuienAdministra(q); err != nil {
		return nil, err
	}
	return s.repo.VentasPorEstado()
}

func (s *ServicioReportes) Embudo(q Quien) ([]FilaEmbudo, error) {
	if err := soloQuienAdministra(q); err != nil {
		return nil, err
	}
	return s.repo.Embudo()
}
