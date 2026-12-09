package nutricion

import (
	"fmt"
	"slices"
	"strings"
	"time"
)

// La máquina de estados del plan nutricional. «pagado» solo lo pone el
// pago aprobado (ResolverPago): nadie lo puede pedir con un PATCH.
var siguientes = map[string][]string{
	"pendiente":  {"activo", "cancelado"},
	"activo":     {"pagado", "finalizado", "cancelado"},
	"pagado":     {"finalizado", "cancelado"},
	"finalizado": {},
	"cancelado":  {},
}

// EstadoPagado es el estado del plan cuando su pago se aprobó.
const EstadoPagado = "pagado"

// PuedePasar dice si la máquina de estados deja ir de «de» a «a».
func PuedePasar(de, a string) bool {
	return slices.Contains(siguientes[de], a)
}

// EstadosValidos lista los estados, en orden, para el contrato y los reportes.
var EstadosValidos = []string{"pendiente", "activo", "pagado", "finalizado", "cancelado"}

type ServicioPlanes struct {
	Repositorio RepositorioPlanes
	avisos      Avisador         // si es nil, el servicio no avisa
	pagos       RepositorioPagos // si es nil, no se puede pagar
	detalles    RepositorioDetalles
	embudo      Embudo // si es nil, no se anota el embudo
	// ahora: la hora para los vencimientos. Si es nil, la del reloj (RelojCon).
	ahora func() time.Time
}

func NuevoServicioPlanes(repo RepositorioPlanes) *ServicioPlanes {
	return &ServicioPlanes{Repositorio: repo}
}

// AvisarCon conecta los avisos. Sin llamarla, el servicio funciona igual,
// sin avisar: por eso las pruebas anteriores no cambian.
func (s *ServicioPlanes) AvisarCon(a Avisador) { s.avisos = a }

// DetallesCon conecta el repositorio de los detalles del plan.
func (s *ServicioPlanes) DetallesCon(d RepositorioDetalles) { s.detalles = d }

// Crear crea un nuevo plan nutricional.
// El estado inicial siempre lo decide el servidor.
func (s *ServicioPlanes) Crear(plan PlanNutricional) (PlanNutricional, error) {
	plan.Descripcion = strings.TrimSpace(plan.Descripcion)
	if plan.IdMascota == 0 || plan.Descripcion == "" {
		return PlanNutricional{}, fmt.Errorf("%w: el plan necesita la mascota y una descripción", ErrDatosInvalidos)
	}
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
	if nuevoEstado == EstadoPagado {
		return PlanNutricional{}, fmt.Errorf("%w: un plan queda pagado solo cuando se aprueba su pago",
			ErrTransicionNoPermitida)
	}

	plan, err := s.Repositorio.Obtener(id)
	if err != nil {
		return PlanNutricional{}, err
	}

	if !PuedePasar(plan.Estado, nuevoEstado) {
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
	// Cancelado con un pago esperando confirmación: ese pago ya no vale.
	if nuevoEstado == "cancelado" {
		if err := s.anularPagoEnCurso(plan.ID); err != nil {
			return PlanNutricional{}, err
		}
	}

	// Después de guardar: no se avisa de algo que no quedó en la base.
	// Se le avisa al dueño del plan, y a nadie más.
	if s.avisos != nil {
		s.avisos.Enviar(plan.Dueno, Aviso{Tipo: "estado_cambiado", ID: plan.ID, Estado: plan.Estado})
	}

	return plan, nil
}

// ---- Las reglas de permiso (hito 3): las dos puertas, HTTP y MCP, pasan por aquí.

// ListarPara: quien administra ve todos los planes; los demás, solo los suyos.
func (s *ServicioPlanes) ListarPara(q Quien, estado string) ([]PlanNutricional, error) {
	if estado != "" && !slices.Contains(EstadosValidos, estado) {
		return nil, ErrEstadoInvalido
	}
	if q.Administra {
		return s.Repositorio.Listar(estado)
	}
	return s.Repositorio.ListarDe(q.Nombre, estado)
}

// VerPara: un plan que no es suyo no se muestra (403).
func (s *ServicioPlanes) VerPara(q Quien, id uint) (PlanNutricional, error) {
	plan, err := s.Repositorio.Obtener(id)
	if err != nil {
		return PlanNutricional{}, err
	}
	if !q.puedeVer(plan.Dueno) {
		return PlanNutricional{}, ErrNoEsSuyo
	}
	return plan, nil
}

// CrearPor: el plan queda a nombre de quien lo pide, diga lo que diga el pedido.
func (s *ServicioPlanes) CrearPor(q Quien, plan PlanNutricional) (PlanNutricional, error) {
	plan.Dueno = q.Nombre
	return s.Crear(plan)
}

// CambiarEstadoPor: solo quien administra cambia el estado (403). Después,
// la máquina de estados de siempre (422).
func (s *ServicioPlanes) CambiarEstadoPor(q Quien, id uint, nuevo string) (PlanNutricional, error) {
	if !q.Administra {
		return PlanNutricional{}, fmt.Errorf("%w: solo el veterinario cambia el estado de un plan", ErrSinPermiso)
	}
	return s.CambiarEstado(id, nuevo)
}
