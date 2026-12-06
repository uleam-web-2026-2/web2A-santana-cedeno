package nutricion

import "time"

// Las entidades del negocio. No importan GORM: las etiquetas gorm solo las
// lee internal/almacen. Lo que sale por HTTP son los DTO de transporte.

type Mascota struct {
	ID          uint `gorm:"primaryKey"`
	Nombre      string
	Especie     string
	Raza        string
	Peso        string
	EstadoSalud string
	// Dueno es el nombre de quien la registró: sale del token.
	Dueno    string    `gorm:"not null;default:'';index"`
	CreadaEn time.Time `gorm:"autoCreateTime"`
}

type PlanNutricional struct {
	ID          uint `gorm:"primaryKey"`
	IdMascota   uint
	Estado      string
	Descripcion string
	FechaInicio string
	FechaFin    string
	// Dueno es el nombre de quien creó el plan. Sale del token, no del
	// cuerpo, y es la misma llave con la que Avisos busca las conexiones.
	Dueno string `gorm:"not null;default:''"`
}

type DetalleNutricional struct {
	ID                uint `gorm:"primaryKey"`
	IdPlanNutricional uint `gorm:"index"`
	TipoAlimento      string
	Cantidad          string
	Frecuencia        string
	Suplementos       string
}

type Cita struct {
	ID        uint `gorm:"primaryKey"`
	IdMascota uint
	Fecha     string
	Motivo    string
	// Dueno: quien pidió la cita (del token).
	Dueno string `gorm:"not null;default:'';index"`
}
