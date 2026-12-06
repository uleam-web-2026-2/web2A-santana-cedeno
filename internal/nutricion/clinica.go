package nutricion

import (
	"fmt"
	"strings"
	"time"
)

// RepositorioMascotas y RepositorioCitas: el dueño "" quiere decir todas.
type RepositorioMascotas interface {
	Crear(m *Mascota) error
	Listar(dueno string) ([]Mascota, error)
	Obtener(id uint) (Mascota, error)
}

type RepositorioCitas interface {
	Crear(c *Cita) error
	Listar(dueno string) ([]Cita, error)
}

// ServicioClinica atiende las mascotas y las citas, con las mismas reglas:
// cada cliente ve y crea lo suyo; el veterinario ve todo.
type ServicioClinica struct {
	mascotas RepositorioMascotas
	citas    RepositorioCitas
}

func NuevoServicioClinica(m RepositorioMascotas, c RepositorioCitas) *ServicioClinica {
	return &ServicioClinica{mascotas: m, citas: c}
}

var especies = []string{"perro", "gato", "conejo", "ave", "otro"}

func (s *ServicioClinica) MascotasPara(q Quien) ([]Mascota, error) {
	return s.mascotas.Listar(q.filtro())
}

func (s *ServicioClinica) RegistrarMascota(q Quien, m Mascota) (Mascota, error) {
	m.Nombre = strings.TrimSpace(m.Nombre)
	m.Especie = strings.ToLower(strings.TrimSpace(m.Especie))
	if len([]rune(m.Nombre)) < 2 || len([]rune(m.Nombre)) > 40 {
		return Mascota{}, fmt.Errorf("%w: el nombre de la mascota tiene de 2 a 40 letras", ErrDatosInvalidos)
	}
	valida := false
	for _, e := range especies {
		valida = valida || e == m.Especie
	}
	if !valida {
		return Mascota{}, fmt.Errorf("%w: la especie es perro, gato, conejo, ave u otro", ErrDatosInvalidos)
	}
	m.Dueno = q.Nombre
	if err := s.mascotas.Crear(&m); err != nil {
		return Mascota{}, err
	}
	return m, nil
}

// MascotaPara revisa que la mascota exista y sea de quien pide.
func (s *ServicioClinica) MascotaPara(q Quien, id uint) (Mascota, error) {
	m, err := s.mascotas.Obtener(id)
	if err != nil {
		return Mascota{}, err
	}
	if !q.puedeVer(m.Dueno) {
		return Mascota{}, ErrNoEsSuyo
	}
	return m, nil
}

func (s *ServicioClinica) CitasPara(q Quien) ([]Cita, error) {
	return s.citas.Listar(q.filtro())
}

func (s *ServicioClinica) AgendarCita(q Quien, c Cita) (Cita, error) {
	c.Motivo = strings.TrimSpace(c.Motivo)
	if c.IdMascota == 0 || c.Motivo == "" {
		return Cita{}, fmt.Errorf("%w: la cita necesita la mascota y el motivo", ErrDatosInvalidos)
	}
	fecha, err := time.Parse("2006-01-02", c.Fecha)
	if err != nil {
		return Cita{}, fmt.Errorf("%w: la fecha va como AAAA-MM-DD", ErrDatosInvalidos)
	}
	if fecha.Before(time.Now().AddDate(0, 0, -1)) {
		return Cita{}, fmt.Errorf("%w: la fecha de la cita ya pasó", ErrDatosInvalidos)
	}
	if _, err := s.MascotaPara(q, c.IdMascota); err != nil {
		return Cita{}, err
	}
	c.Dueno = q.Nombre
	if err := s.citas.Crear(&c); err != nil {
		return Cita{}, err
	}
	return c, nil
}
