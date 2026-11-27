package nutricion

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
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
	Repositorio         RepositorioPlanes
	RepositorioMascotas RepositorioMascotas
	avisos              Avisador
}

func NuevoServicioPlanes(repo RepositorioPlanes) *ServicioPlanes {
	return &ServicioPlanes{Repositorio: repo}
}

// ConfigurarRepositorioMascotas permite configurar el repositorio de mascotas.
func (s *ServicioPlanes) ConfigurarRepositorioMascotas(repo RepositorioMascotas) {
	s.RepositorioMascotas = repo
}

// AvisarCon configura el sistema encargado de enviar avisos.
func (s *ServicioPlanes) AvisarCon(a Avisador) {
	s.avisos = a
}

// Crear crea un nuevo plan nutricional.
// El estado inicial siempre lo decide el servidor.
func (s *ServicioPlanes) Crear(plan PlanNutricional) (PlanNutricional, error) {
	plan.Estado = "pendiente"

	if err := s.Repositorio.Crear(&plan); err != nil {
		return PlanNutricional{}, err
	}

	return plan, nil
}

// CambiarEstado modifica el estado de un plan y avisa a su propietario.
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

	// Primero se guarda el cambio.
	if err := s.Repositorio.Guardar(plan); err != nil {
		return PlanNutricional{}, err
	}

	// Después de guardar correctamente, se avisa al propietario.
	if s.avisos != nil {
		propietarioID := strconv.FormatUint(uint64(plan.IdUsuario), 10)

		s.avisos.Enviar(
			propietarioID,
			Aviso{
				Tipo:   "estado_cambiado",
				ID:     plan.ID,
				Estado: plan.Estado,
			},
		)
	}

	return plan, nil
}
