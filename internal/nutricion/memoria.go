package nutricion

import (
	"sort"
	"sync"
)

// Repositorios en memoria para mascotas, citas y detalles: sirven para las
// pruebas del negocio y para correr la API sin base. No importan GORM.

type MemoriaClinica struct {
	mu       sync.Mutex
	mascotas map[uint]Mascota
	citas    map[uint]Cita
	detalles map[uint]DetalleNutricional
}

func NuevaMemoriaClinica() *MemoriaClinica {
	return &MemoriaClinica{mascotas: map[uint]Mascota{}, citas: map[uint]Cita{}, detalles: map[uint]DetalleNutricional{}}
}

// Mascotas, Citas y Detalles devuelven cada repositorio.
func (m *MemoriaClinica) Mascotas() RepositorioMascotas { return memMascotas{m} }
func (m *MemoriaClinica) Citas() RepositorioCitas       { return memCitas{m} }
func (m *MemoriaClinica) Detalles() RepositorioDetalles { return memDetalles{m} }

type memMascotas struct{ *MemoriaClinica }

func (r memMascotas) Crear(x *Mascota) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	x.ID = uint(len(r.mascotas) + 1)
	r.mascotas[x.ID] = *x
	return nil
}

func (r memMascotas) Listar(dueno string) ([]Mascota, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	lista := []Mascota{}
	for _, x := range r.mascotas {
		if dueno == "" || x.Dueno == dueno {
			lista = append(lista, x)
		}
	}
	sort.Slice(lista, func(i, j int) bool { return lista[i].ID < lista[j].ID })
	return lista, nil
}

func (r memMascotas) Obtener(id uint) (Mascota, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	x, ok := r.mascotas[id]
	if !ok {
		return Mascota{}, ErrNoEncontrado
	}
	return x, nil
}

type memCitas struct{ *MemoriaClinica }

func (r memCitas) Crear(x *Cita) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	x.ID = uint(len(r.citas) + 1)
	r.citas[x.ID] = *x
	return nil
}

func (r memCitas) Listar(dueno string) ([]Cita, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	lista := []Cita{}
	for _, x := range r.citas {
		if dueno == "" || x.Dueno == dueno {
			lista = append(lista, x)
		}
	}
	sort.Slice(lista, func(i, j int) bool { return lista[i].ID < lista[j].ID })
	return lista, nil
}

type memDetalles struct{ *MemoriaClinica }

func (r memDetalles) Crear(x *DetalleNutricional) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	x.ID = uint(len(r.detalles) + 1)
	r.detalles[x.ID] = *x
	return nil
}

func (r memDetalles) ListarDePlan(planID uint) ([]DetalleNutricional, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	lista := []DetalleNutricional{}
	for _, x := range r.detalles {
		if x.IdPlanNutricional == planID {
			lista = append(lista, x)
		}
	}
	sort.Slice(lista, func(i, j int) bool { return lista[i].ID < lista[j].ID })
	return lista, nil
}
