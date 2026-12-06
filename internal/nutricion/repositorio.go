package nutricion

import (
	"errors"
	"sort"
	"sync"
)

var ErrPlanNoEncontrado = errors.New("plan nutricional no encontrado")

// RepositorioPlanes define cómo se consultan y guardan los planes. El
// negocio solo conoce esta interfaz: la base (GORM y sqlc) vive en
// internal/almacen, y las pruebas usan RepositorioMemoria.
type RepositorioPlanes interface {
	Obtener(id uint) (PlanNutricional, error)
	Crear(plan *PlanNutricional) error
	Guardar(plan PlanNutricional) error
	// Listar devuelve todos los planes; con estado, solo los de ese estado.
	Listar(estado string) ([]PlanNutricional, error)
	// ListarDe devuelve solo los planes de un dueño.
	ListarDe(dueno, estado string) ([]PlanNutricional, error)
}

// RepositorioMemoria permite trabajar sin una base de datos.
type RepositorioMemoria struct {
	mu     sync.Mutex
	Planes map[uint]PlanNutricional
}

func NuevoRepositorioMemoria(planes map[uint]PlanNutricional) *RepositorioMemoria {
	if planes == nil {
		planes = make(map[uint]PlanNutricional)
	}

	return &RepositorioMemoria{Planes: planes}
}

func (r *RepositorioMemoria) Obtener(id uint) (PlanNutricional, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	plan, existe := r.Planes[id]
	if !existe {
		return PlanNutricional{}, ErrPlanNoEncontrado
	}

	return plan, nil
}

func (r *RepositorioMemoria) Crear(plan *PlanNutricional) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	var nuevoID uint = 1

	for id := range r.Planes {
		if id >= nuevoID {
			nuevoID = id + 1
		}
	}

	plan.ID = nuevoID
	r.Planes[plan.ID] = *plan

	return nil
}

func (r *RepositorioMemoria) Guardar(plan PlanNutricional) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, existe := r.Planes[plan.ID]; !existe {
		return ErrPlanNoEncontrado
	}
	r.Planes[plan.ID] = plan
	return nil
}

func (r *RepositorioMemoria) Listar(estado string) ([]PlanNutricional, error) {
	return r.ListarDe("", estado)
}

func (r *RepositorioMemoria) ListarDe(dueno, estado string) ([]PlanNutricional, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	lista := []PlanNutricional{}
	for _, p := range r.Planes {
		if (dueno == "" || p.Dueno == dueno) && (estado == "" || p.Estado == estado) {
			lista = append(lista, p)
		}
	}
	sort.Slice(lista, func(i, j int) bool { return lista[i].ID < lista[j].ID })
	return lista, nil
}
