package nutricion

import (
	"errors"
	"fmt"
	"slices"
)

var ErrEstadoInvalido = errors.New("estado solicitado no permitido")
var ErrTransicionNoPermitida = errors.New("transición de estado no permitida")

var siguientes = map[string][]string{
	"pendiente":  {"activo", "cancelado"},
	"activo":     {"finalizado", "cancelado"},
	"finalizado": {},
	"cancelado":  {},
}

type ServicioPlanes struct {
	Repositorio RepositorioPlanes
	avisos      Avisador // si es nil, el servicio no avisa
}

func NuevoServicioPlanes(repo RepositorioPlanes) *ServicioPlanes {
	return &ServicioPlanes{Repositorio: repo}
}

// AvisarCon conecta los avisos. Sin llamarla, el servicio funciona igual,
// sin avisar: por eso las pruebas anteriores no cambian.
func (s *ServicioPlanes) AvisarCon(a Avisador) { s.avisos = a }

// Crear crea un nuevo plan nutricional.
// El estado inicial siempre lo decide el servidor.
func (s *ServicioPlanes) Crear(plan PlanNutricional) (PlanNutricional, error) {
	plan.Estado = "pendiente"

	if err := s.Repositorio.Crear(&plan); err != nil {
		return PlanNutricional{}, err
	}

	// Reto: después de guardar, se avisa al negocio que hay un plan nuevo.
	// El servicio no sabe qué rol administra: eso lo decide Avisos.
	if s.avisos != nil {
		s.avisos.EnviarAlNegocio(plan.Dueno, Aviso{Tipo: "plan_nuevo", ID: plan.ID, Estado: plan.Estado})
	}

	return plan, nil
}

func (s *ServicioPlanes) CambiarEstado(id uint, nuevoEstado string) (PlanNutricional, error) {
	if _, existe := siguientes[nuevoEstado]; !existe {
		return PlanNutricional{}, ErrEstadoInvalido
	}

	plan, err := s.Repositorio.Obtener(id)
	if err != nil {
		return PlanNutricional{}, err
	}

	if !slices.Contains(siguientes[plan.Estado], nuevoEstado) {
		return PlanNutricional{}, fmt.Errorf(
			"%w: de %s no se puede pasar a %s",
			ErrTransicionNoPermitida,
			plan.Estado,
			nuevoEstado,
		)
	}

	plan.Estado = nuevoEstado

	if err := s.Repositorio.Guardar(plan); err != nil {
		return PlanNutricional{}, err
	}

	// Después de guardar: no se avisa de algo que no quedó en la base.
	// Se le avisa al dueño del plan, y a nadie más.
	if s.avisos != nil {
		s.avisos.Enviar(plan.Dueno, Aviso{Tipo: "estado_cambiado", ID: plan.ID, Estado: plan.Estado})
	}

	return plan, nil
}
