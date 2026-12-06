package almacen

import (
	"errors"

	"gorm.io/gorm"

	"mesa-ayuda/internal/nutricion"
)

// Mascotas, Citas y Detalles: las otras entidades, con GORM y parámetros.

type Mascotas struct{ DB *gorm.DB }

var _ nutricion.RepositorioMascotas = (*Mascotas)(nil)

func (a *Mascotas) Crear(m *nutricion.Mascota) error { return a.DB.Create(m).Error }

func (a *Mascotas) Listar(dueno string) ([]nutricion.Mascota, error) {
	lista := []nutricion.Mascota{}
	q := a.DB.Order("id")
	if dueno != "" {
		q = q.Where("dueno = ?", dueno)
	}
	return lista, q.Find(&lista).Error
}

func (a *Mascotas) Obtener(id uint) (nutricion.Mascota, error) {
	var m nutricion.Mascota
	err := a.DB.First(&m, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return m, nutricion.ErrNoEncontrado
	}
	return m, err
}

type Citas struct{ DB *gorm.DB }

var _ nutricion.RepositorioCitas = (*Citas)(nil)

func (a *Citas) Crear(c *nutricion.Cita) error { return a.DB.Create(c).Error }

func (a *Citas) Listar(dueno string) ([]nutricion.Cita, error) {
	lista := []nutricion.Cita{}
	q := a.DB.Order("fecha, id")
	if dueno != "" {
		q = q.Where("dueno = ?", dueno)
	}
	return lista, q.Find(&lista).Error
}

type Detalles struct{ DB *gorm.DB }

var _ nutricion.RepositorioDetalles = (*Detalles)(nil)

func (a *Detalles) Crear(d *nutricion.DetalleNutricional) error { return a.DB.Create(d).Error }

func (a *Detalles) ListarDePlan(planID uint) ([]nutricion.DetalleNutricional, error) {
	lista := []nutricion.DetalleNutricional{}
	return lista, a.DB.Where("id_plan_nutricional = ?", planID).Order("id").Find(&lista).Error
}
