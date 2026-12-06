package cuentas

import (
	"errors"
	"testing"
	"time"

	"mesa-ayuda/internal/sesion"
)

// repoFalso: la tabla de usuarios en un mapa. Sin base de datos.
type repoFalso struct {
	usuarios map[string]sesion.Usuario
	llegadas map[string]time.Time
}

func nuevoRepo() *repoFalso {
	return &repoFalso{usuarios: map[string]sesion.Usuario{}, llegadas: map[string]time.Time{}}
}

func (r *repoFalso) Buscar(nombreOCorreo string) (sesion.Usuario, error) {
	for _, u := range r.usuarios {
		if u.Nombre == nombreOCorreo || u.Correo == nombreOCorreo {
			return u, nil
		}
	}
	return sesion.Usuario{}, ErrUsuarioNoExiste
}

func (r *repoFalso) CrearConEvento(u *sesion.Usuario, llegada time.Time) error {
	if _, ya := r.usuarios[u.Nombre]; ya {
		return ErrYaExiste
	}
	u.ID = uint(len(r.usuarios) + 1)
	r.usuarios[u.Nombre] = *u
	r.llegadas[u.Nombre] = llegada
	return nil
}

func TestRegistrarEsSiempreClienteYGuardaElOrigen(t *testing.T) {
	repo := nuevoRepo()
	s := NuevoServicio(repo)
	u, err := s.Registrar(Registro{Nombre: "Carla Mendoza", Correo: "Carla@Correo.ec", Clave: "croquetas-2026",
		Origen: "Instagram", AceptaContacto: true})
	if err != nil {
		t.Fatal(err)
	}
	if u.Rol != sesion.RolCliente || u.Origen != "instagram" || !u.AceptaContacto {
		t.Fatalf("usuario: %+v", u)
	}
	if u.ClaveHash == "" || u.ClaveHash == "croquetas-2026" {
		t.Fatal("la contraseña tiene que guardarse con bcrypt")
	}
	if _, err := s.Ingresar("Carla Mendoza", "croquetas-2026"); err != nil {
		t.Fatalf("no pudo ingresar con su contraseña: %v", err)
	}
}

func TestOrigenRaroQuedaDirecto(t *testing.T) {
	u, err := NuevoServicio(nuevoRepo()).Registrar(Registro{Nombre: "Pedro Pérez", Correo: "pedro@correo.ec",
		Clave: "pedro-2026", Origen: "<script>"})
	if err != nil || u.Origen != "directo" {
		t.Fatalf("origen: %q, %v", u.Origen, err)
	}
}

func TestRegistroInvalido(t *testing.T) {
	s := NuevoServicio(nuevoRepo())
	for _, r := range []Registro{
		{},
		{Nombre: "Al", Correo: "al@correo.ec", Clave: "larga-2026"},
		{Nombre: "Alba Ruiz", Correo: "no-es-correo", Clave: "larga-2026"},
		{Nombre: "Alba Ruiz", Correo: "alba@correo.ec", Clave: "corta"},
	} {
		if _, err := s.Registrar(r); !errors.Is(err, ErrDatosInvalidos) {
			t.Fatalf("%+v: se esperaba ErrDatosInvalidos y llegó %v", r, err)
		}
	}
}

func TestIngresarNoDiceSiElUsuarioExiste(t *testing.T) {
	s := NuevoServicio(nuevoRepo())
	if _, err := s.Registrar(Registro{Nombre: "Carla Mendoza", Correo: "carla@correo.ec", Clave: "croquetas-2026"}); err != nil {
		t.Fatal(err)
	}
	_, errClave := s.Ingresar("Carla Mendoza", "otra-clave")
	_, errNombre := s.Ingresar("Nadie", "otra-clave")
	if !errors.Is(errClave, ErrCredenciales) || !errors.Is(errNombre, ErrCredenciales) {
		t.Fatalf("los dos tienen que ser ErrCredenciales: %v · %v", errClave, errNombre)
	}
}
