package sesion

import "time"

// Usuario es la cuenta con la que se inicia sesión. Su tabla la maneja
// internal/almacen; aquí no se importa GORM (las etiquetas no lo necesitan).
type Usuario struct {
	ID        uint   `gorm:"primaryKey"`
	Nombre    string `gorm:"uniqueIndex;not null"`
	Correo    string `gorm:"uniqueIndex;not null"`
	Rol       string `gorm:"not null"`
	ClaveHash string `gorm:"not null"`
	// Origen: el código ?ref= con el que llegó (tiktok, instagram…), o "directo".
	Origen string `gorm:"not null;default:'directo'"`
	// AceptaContacto: si aceptó que le escriban para una pregunta corta.
	AceptaContacto bool      `gorm:"not null;default:false"`
	CreadoEn       time.Time `gorm:"autoCreateTime"`
}

// Administra dice si el rol de la sesión administra el negocio: el
// veterinario ve todos los registros y cambia el estado de los planes.
func (s Sesion) Administra() bool { return s.Rol == RolVeterinario }
