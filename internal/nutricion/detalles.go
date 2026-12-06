package nutricion

import (
	"fmt"
	"strings"
)

// RepositorioDetalles guarda los detalles (alimento, cantidad, frecuencia)
// de cada plan.
type RepositorioDetalles interface {
	Crear(d *DetalleNutricional) error
	ListarDePlan(planID uint) ([]DetalleNutricional, error)
}

// AgregarDetalle: solo el veterinario arma el detalle de un plan.
func (s *ServicioPlanes) AgregarDetalle(q Quien, d DetalleNutricional) (DetalleNutricional, error) {
	if !q.Administra {
		return DetalleNutricional{}, fmt.Errorf("%w: solo el veterinario agrega detalles a un plan", ErrSinPermiso)
	}
	d.TipoAlimento = strings.TrimSpace(d.TipoAlimento)
	d.Cantidad = strings.TrimSpace(d.Cantidad)
	d.Frecuencia = strings.TrimSpace(d.Frecuencia)
	if d.IdPlanNutricional == 0 || d.TipoAlimento == "" || d.Cantidad == "" || d.Frecuencia == "" {
		return DetalleNutricional{}, fmt.Errorf("%w: el detalle necesita el plan, el alimento, la cantidad y la frecuencia", ErrDatosInvalidos)
	}
	if _, err := s.Repositorio.Obtener(d.IdPlanNutricional); err != nil {
		return DetalleNutricional{}, err
	}
	if err := s.detalles.Crear(&d); err != nil {
		return DetalleNutricional{}, err
	}
	return d, nil
}

// DetallesPara: los detalles de un plan que la persona puede ver.
func (s *ServicioPlanes) DetallesPara(q Quien, planID uint) ([]DetalleNutricional, error) {
	if _, err := s.VerPara(q, planID); err != nil {
		return nil, err
	}
	return s.detalles.ListarDePlan(planID)
}
