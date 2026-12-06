package almacen

import (
	"errors"
	"time"

	"gorm.io/gorm"

	"mesa-ayuda/internal/cuentas"
	"mesa-ayuda/internal/sesion"
)

// Evento es una fila del embudo de la red social: por cada usuario, de
// dónde llegó, cuándo llegó, cuándo se registró y cuándo pagó su plan
// con el cupón.
type Evento struct {
	ID          uint      `gorm:"primaryKey"`
	UsuarioID   uint      `gorm:"uniqueIndex;not null"`
	Origen      string    `gorm:"not null"`
	LlegadaEn   time.Time `gorm:"not null"`
	RegistroEn  time.Time `gorm:"not null"`
	OperacionEn *time.Time
}

func (Evento) TableName() string { return "eventos" }

type Usuarios struct{ DB *gorm.DB }

var _ cuentas.Repositorio = (*Usuarios)(nil)

func (a *Usuarios) Buscar(nombreOCorreo string) (sesion.Usuario, error) {
	var u sesion.Usuario
	res := a.DB.Where("nombre = ? OR correo = lower(?)", nombreOCorreo, nombreOCorreo).Limit(1).Find(&u)
	if res.Error == nil && res.RowsAffected == 0 {
		return u, cuentas.ErrUsuarioNoExiste
	}
	return u, res.Error
}

// CrearConEvento: la cuenta y su evento del embudo, juntos o ninguno.
func (a *Usuarios) CrearConEvento(u *sesion.Usuario, llegada time.Time) error {
	return a.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(u).Error; err != nil {
			if errors.Is(err, gorm.ErrDuplicatedKey) {
				return cuentas.ErrYaExiste
			}
			return err
		}
		return tx.Create(&Evento{UsuarioID: u.ID, Origen: u.Origen,
			LlegadaEn: llegada, RegistroEn: u.CreadoEn}).Error
	})
}

// OperacionConCupon anota la primera vez que la persona pagó un plan con
// el cupón (cumple nutricion.Embudo).
func (a *Usuarios) OperacionConCupon(usuario string, cuando time.Time) error {
	return a.DB.Exec(`UPDATE eventos SET operacion_en = ?
		WHERE operacion_en IS NULL
		AND usuario_id = (SELECT id FROM usuarios WHERE nombre = ?)`, cuando, usuario).Error
}
