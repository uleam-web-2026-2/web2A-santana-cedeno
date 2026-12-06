package almacen

import (
	"context"
	"database/sql"
	"errors"

	"mesa-ayuda/internal/almacen/filas"
	"mesa-ayuda/internal/nutricion"
)

// RepositorioPlanesSqlc usa sqlc para buscar y guardar un plan, y GORM
// (el que lleva dentro) para lo demás.
type RepositorioPlanesSqlc struct {
	*RepositorioGORM
	Conexion *sql.DB
	q        *filas.Queries
}

// Comprobación en tiempo de compilación:
// RepositorioPlanesSqlc debe cumplir RepositorioPlanes.
var _ nutricion.RepositorioPlanes = (*RepositorioPlanesSqlc)(nil)

func NuevoRepositorioPlanesSqlc(
	g *RepositorioGORM,
	conexion *sql.DB,
) *RepositorioPlanesSqlc {
	return &RepositorioPlanesSqlc{
		RepositorioGORM: g,
		Conexion:        conexion,
		q:               filas.New(conexion),
	}
}

// Obtener usa sqlc para buscar un plan por su ID.
func (r *RepositorioPlanesSqlc) Obtener(id uint) (nutricion.PlanNutricional, error) {
	fila, err := r.q.BuscarPlan(
		context.Background(),
		int64(id),
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nutricion.PlanNutricional{}, nutricion.ErrPlanNoEncontrado
	}

	if err != nil {
		return nutricion.PlanNutricional{}, err
	}

	return nutricion.PlanNutricional{
		ID:          uint(fila.ID),
		IdMascota:   uint(fila.IDMascota),
		Estado:      fila.Estado,
		Descripcion: fila.Descripcion,
		FechaInicio: fila.FechaInicio,
		FechaFin:    fila.FechaFin,
		Dueno:       fila.Dueno,
	}, nil
}

// Guardar usa sqlc para actualizar el plan.
func (r *RepositorioPlanesSqlc) Guardar(plan nutricion.PlanNutricional) error {
	filasAfectadas, err := r.q.GuardarPlan(
		context.Background(),
		filas.GuardarPlanParams{
			ID:          int64(plan.ID),
			IDMascota:   int64(plan.IdMascota),
			Estado:      plan.Estado,
			Descripcion: plan.Descripcion,
			FechaInicio: plan.FechaInicio,
			FechaFin:    plan.FechaFin,
			Dueno:       plan.Dueno,
		},
	)

	if err == nil && filasAfectadas == 0 {
		return nutricion.ErrPlanNoEncontrado
	}

	return err
}
