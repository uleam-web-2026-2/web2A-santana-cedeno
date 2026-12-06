// Package cuentas es el negocio de las cuentas: registrarse e iniciar
// sesión. No sabe de HTTP ni de la base: recibe un Repositorio.
package cuentas

import (
	"errors"
	"fmt"
	"net/mail"
	"regexp"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"mesa-ayuda/internal/sesion"
)

var (
	ErrDatosInvalidos  = errors.New("datos inválidos")
	ErrYaExiste        = errors.New("ya existe una cuenta con ese nombre o correo")
	ErrCredenciales    = errors.New("usuario o contraseña incorrectos")
	ErrUsuarioNoExiste = errors.New("el usuario no existe")
)

// Repositorio es lo que el negocio necesita de la tabla de usuarios.
type Repositorio interface {
	// Buscar encuentra la cuenta por su nombre o su correo.
	Buscar(nombreOCorreo string) (sesion.Usuario, error)
	// CrearConEvento guarda la cuenta y su fila en la tabla de eventos del
	// embudo (origen, llegada y registro), en una sola transacción.
	CrearConEvento(u *sesion.Usuario, llegada time.Time) error
}

type Servicio struct {
	repo Repositorio
}

func NuevoServicio(r Repositorio) *Servicio { return &Servicio{repo: r} }

// Registro es lo que manda la pantalla de registro.
type Registro struct {
	Nombre         string
	Correo         string
	Clave          string
	Origen         string    // el ?ref= de la publicación, si llegó por ahí
	LlegadaEn      time.Time // cuándo abrió el cliente con ese enlace
	AceptaContacto bool
}

var origenValido = regexp.MustCompile(`^[a-z0-9_-]{1,30}$`)

// Registrar crea una cuenta de cliente. El rol no lo elige la persona:
// quien se registra es cliente. Al veterinario lo crea la clínica.
func (s *Servicio) Registrar(r Registro) (sesion.Usuario, error) {
	r.Nombre = strings.TrimSpace(r.Nombre)
	r.Correo = strings.ToLower(strings.TrimSpace(r.Correo))
	r.Origen = strings.ToLower(strings.TrimSpace(r.Origen))
	if n := len([]rune(r.Nombre)); n < 3 || n > 60 {
		return sesion.Usuario{}, fmt.Errorf("%w: el nombre tiene de 3 a 60 letras", ErrDatosInvalidos)
	}
	if _, err := mail.ParseAddress(r.Correo); err != nil || !strings.Contains(r.Correo, "@") {
		return sesion.Usuario{}, fmt.Errorf("%w: el correo no es válido", ErrDatosInvalidos)
	}
	if len(r.Clave) < 8 || len(r.Clave) > 72 {
		return sesion.Usuario{}, fmt.Errorf("%w: la contraseña tiene de 8 a 72 caracteres", ErrDatosInvalidos)
	}
	if r.Origen == "" || !origenValido.MatchString(r.Origen) {
		r.Origen = "directo"
	}
	ahora := time.Now()
	if r.LlegadaEn.IsZero() || r.LlegadaEn.After(ahora) {
		r.LlegadaEn = ahora
	}
	if _, err := s.repo.Buscar(r.Nombre); err == nil {
		return sesion.Usuario{}, ErrYaExiste
	}
	if _, err := s.repo.Buscar(r.Correo); err == nil {
		return sesion.Usuario{}, ErrYaExiste
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(r.Clave), bcrypt.DefaultCost)
	if err != nil {
		return sesion.Usuario{}, err
	}
	u := sesion.Usuario{
		Nombre: r.Nombre, Correo: r.Correo, Rol: sesion.RolCliente,
		ClaveHash: string(hash), Origen: r.Origen, AceptaContacto: r.AceptaContacto,
	}
	if err := s.repo.CrearConEvento(&u, r.LlegadaEn); err != nil {
		return sesion.Usuario{}, err
	}
	return u, nil
}

// Ingresar revisa la contraseña. El error es el mismo si el usuario no
// existe o si la contraseña está mal: así no se sabe qué cuentas hay.
func (s *Servicio) Ingresar(usuario, clave string) (sesion.Usuario, error) {
	u, err := s.repo.Buscar(strings.TrimSpace(usuario))
	if errors.Is(err, ErrUsuarioNoExiste) {
		return sesion.Usuario{}, ErrCredenciales
	}
	if err != nil {
		return sesion.Usuario{}, err
	}
	if bcrypt.CompareHashAndPassword([]byte(u.ClaveHash), []byte(clave)) != nil {
		return sesion.Usuario{}, ErrCredenciales
	}
	return u, nil
}
