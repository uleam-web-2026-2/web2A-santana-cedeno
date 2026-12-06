package almacen

import (
	"errors"

	"gorm.io/gorm"

	"mesa-ayuda/internal/nutricion"
)

// RepositorioGORM guarda los planes con GORM. Todas las consultas van con
// parámetros (?): nunca se arma SQL concatenando texto.
type RepositorioGORM struct {
	DB *gorm.DB
}

var _ nutricion.RepositorioPlanes = (*RepositorioGORM)(nil)

func NuevoRepositorioGORM(db *gorm.DB) *RepositorioGORM {
	return &RepositorioGORM{DB: db}
}

func (r *RepositorioGORM) Obtener(id uint) (nutricion.PlanNutricional, error) {
	var plan nutricion.PlanNutricional

	err := r.DB.First(&plan, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nutricion.PlanNutricional{}, nutricion.ErrPlanNoEncontrado
	}

	return plan, err
}

func (r *RepositorioGORM) Crear(plan *nutricion.PlanNutricional) error {
	return r.DB.Create(plan).Error
}

func (r *RepositorioGORM) Guardar(plan nutricion.PlanNutricional) error {
	return r.DB.Save(&plan).Error
}

func (r *RepositorioGORM) Listar(estado string) ([]nutricion.PlanNutricional, error) {
	return r.ListarDe("", estado)
}

func (r *RepositorioGORM) ListarDe(dueno, estado string) ([]nutricion.PlanNutricional, error) {
	lista := []nutricion.PlanNutricional{}
	q := r.DB.Order("id")
	if dueno != "" {
		q = q.Where("dueno = ?", dueno)
	}
	if estado != "" {
		q = q.Where("estado = ?", estado)
	}
	return lista, q.Find(&lista).Error
}
