package transporte

import (
	"errors"
	"log/slog"
	"net/http"
	"time"

	"mesa-ayuda/internal/cuentas"
	"mesa-ayuda/internal/respuesta"
	"mesa-ayuda/internal/sesion"
)

// Cuentas es la puerta HTTP del registro y el inicio de sesión.
type Cuentas struct {
	Servicio *cuentas.Servicio
	Tokens   *sesion.Tokens
}

// RegistroPeticion: lo que manda la pantalla de registro. origen y
// llegada_en los pone el cliente si la persona llegó con ?ref=.
type RegistroPeticion struct {
	Nombre         string    `json:"nombre"`
	Correo         string    `json:"correo"`
	Clave          string    `json:"clave"`
	Origen         string    `json:"origen"`
	LlegadaEn      time.Time `json:"llegada_en"`
	AceptaContacto bool      `json:"acepta_contacto"`
}

type UsuarioRespuesta struct {
	ID     uint   `json:"id"`
	Nombre string `json:"nombre"`
	Correo string `json:"correo"`
	Rol    string `json:"rol"`
	Origen string `json:"origen"`
}

type SesionRespuesta struct {
	Token   string           `json:"token"`
	Usuario UsuarioRespuesta `json:"usuario"`
}

func nuevoUsuario(u sesion.Usuario) UsuarioRespuesta {
	return UsuarioRespuesta{ID: u.ID, Nombre: u.Nombre, Correo: u.Correo, Rol: u.Rol, Origen: u.Origen}
}

// Registrar: POST /registro. Crea la cuenta (rol cliente) y devuelve el token.
func (m *Cuentas) Registrar(w http.ResponseWriter, r *http.Request) {
	var p RegistroPeticion
	if !leerJSON(w, r, &p) {
		return
	}
	u, err := m.Servicio.Registrar(cuentas.Registro{Nombre: p.Nombre, Correo: p.Correo, Clave: p.Clave,
		Origen: p.Origen, LlegadaEn: p.LlegadaEn, AceptaContacto: p.AceptaContacto})
	if err != nil {
		responderError(w, err)
		return
	}
	slog.Info("registro", "usuario", u.Nombre, "origen", u.Origen)
	m.responderSesion(w, http.StatusCreated, u)
}

// Login: POST /login.
func (m *Cuentas) Login(w http.ResponseWriter, r *http.Request) {
	var pedido struct {
		Usuario string `json:"usuario"`
		Clave   string `json:"clave"`
	}
	if !leerJSON(w, r, &pedido) {
		return
	}
	if pedido.Usuario == "" || pedido.Clave == "" {
		respuesta.Error(w, http.StatusUnprocessableEntity, "datos_invalidos", "Escriba su usuario y su contraseña.")
		return
	}
	u, err := m.Servicio.Ingresar(pedido.Usuario, pedido.Clave)
	if errors.Is(err, cuentas.ErrCredenciales) {
		slog.Info("login", "usuario", pedido.Usuario, "resultado", "rechazado")
		respuesta.Error(w, http.StatusUnauthorized, "credenciales_invalidas", "Usuario o contraseña incorrectos.")
		return
	}
	if err != nil {
		responderError(w, err)
		return
	}
	slog.Info("login", "usuario", u.Nombre, "resultado", "ok")
	m.responderSesion(w, http.StatusOK, u)
}

func (m *Cuentas) responderSesion(w http.ResponseWriter, codigo int, u sesion.Usuario) {
	token, err := m.Tokens.Emitir(u)
	if err != nil {
		responderError(w, err)
		return
	}
	respuesta.Exito(w, codigo, SesionRespuesta{Token: token, Usuario: nuevoUsuario(u)})
}
