package transporte

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"mesa-ayuda/internal/nutricion"
	"mesa-ayuda/internal/respuesta"
	"mesa-ayuda/internal/sesion"
)

// Manejador es la puerta HTTP de los planes, las mascotas, los detalles y
// las citas. No consulta la base: llama a los servicios del negocio.
type Manejador struct {
	Servicio *nutricion.ServicioPlanes
	Clinica  *nutricion.ServicioClinica
	// Planes: solo para las pruebas, cuando no hay Servicio (en memoria).
	Planes map[uint]nutricion.PlanNutricional
}

func (m *Manejador) Rutas(r chi.Router, tokens *sesion.Tokens) {
	// Sin servicios, todo en memoria (las pruebas).
	if m.Servicio == nil || m.Clinica == nil {
		mem := nutricion.NuevaMemoriaClinica()
		if m.Servicio == nil {
			m.Servicio = nutricion.NuevoServicioPlanes(nutricion.NuevoRepositorioMemoria(m.Planes))
			m.Servicio.DetallesCon(mem.Detalles())
		}
		if m.Clinica == nil {
			m.Clinica = nutricion.NuevoServicioClinica(mem.Mascotas(), mem.Citas())
		}
	}

	r.Group(func(r chi.Router) {
		r.Use(sesion.Guardia(tokens))

		r.Get("/mascotas", m.listarMascotas)
		r.Post("/mascotas", m.crearMascota)

		r.Get("/planes", m.listarPlanes)
		r.Post("/planes", m.crearPlan)
		r.Get("/planes/{id}", m.verPlan)
		// SoloRol se queda en el enrutador, pero la regla que vale para las
		// dos puertas (HTTP y MCP) es la del servicio: CambiarEstadoPor.
		r.With(sesion.RequiereRol(sesion.RolVeterinario)).
			Patch("/planes/{id}", m.cambiarEstado)
		r.Get("/planes/{id}/detalles", m.listarDetalles)

		r.Post("/detalles", m.crearDetalle)
		r.Get("/citas", m.listarCitas)
		r.Post("/citas", m.crearCita)
	})
}

func (m *Manejador) listarMascotas(w http.ResponseWriter, r *http.Request) {
	ms, err := m.Clinica.MascotasPara(quien(r))
	if err != nil {
		responderError(w, err)
		return
	}
	respuesta.Exito(w, http.StatusOK, lista(ms, nuevaMascota))
}

func (m *Manejador) crearMascota(w http.ResponseWriter, r *http.Request) {
	var p MascotaPeticion
	if !leerJSON(w, r, &p) {
		return
	}
	creada, err := m.Clinica.RegistrarMascota(quien(r), nutricion.Mascota{Nombre: p.Nombre,
		Especie: p.Especie, Raza: p.Raza, Peso: p.Peso, EstadoSalud: p.EstadoSalud})
	if err != nil {
		responderError(w, err)
		return
	}
	respuesta.Exito(w, http.StatusCreated, nuevaMascota(creada))
}

func (m *Manejador) listarPlanes(w http.ResponseWriter, r *http.Request) {
	planes, err := m.Servicio.ListarPara(quien(r), r.URL.Query().Get("estado"))
	if err != nil {
		responderError(w, err)
		return
	}
	respuesta.Exito(w, http.StatusOK, lista(planes, nuevaRespuesta))
}

func (m *Manejador) verPlan(w http.ResponseWriter, r *http.Request) {
	id, ok := leerID(r)
	if !ok {
		idInvalido(w)
		return
	}
	plan, err := m.Servicio.VerPara(quien(r), id)
	if err != nil {
		responderError(w, err)
		return
	}
	respuesta.Exito(w, http.StatusOK, nuevaRespuesta(plan))
}

func (m *Manejador) crearPlan(w http.ResponseWriter, r *http.Request) {
	var pedido PlanNutricionalPeticion
	if !leerJSON(w, r, &pedido) {
		return
	}
	// El dueño del plan sale del token, no del cuerpo (CrearPor). Así el
	// plan sabe de quién es y a quién avisarle cuando cambie su estado.
	creado, err := m.Servicio.CrearPor(quien(r), pedido.aEntidad())
	if err != nil {
		responderError(w, err)
		return
	}
	respuesta.Exito(w, http.StatusCreated, nuevaRespuesta(creado))
}

func (m *Manejador) cambiarEstado(w http.ResponseWriter, r *http.Request) {
	id, ok := leerID(r)
	if !ok {
		idInvalido(w)
		return
	}
	var pedido struct {
		Estado string `json:"estado"`
	}
	if !leerJSON(w, r, &pedido) {
		return
	}
	plan, err := m.Servicio.CambiarEstadoPor(quien(r), id, pedido.Estado)
	if err != nil {
		responderError(w, err)
		return
	}
	respuesta.Exito(w, http.StatusOK, nuevaRespuesta(plan))
}

func (m *Manejador) listarDetalles(w http.ResponseWriter, r *http.Request) {
	id, ok := leerID(r)
	if !ok {
		idInvalido(w)
		return
	}
	ds, err := m.Servicio.DetallesPara(quien(r), id)
	if err != nil {
		responderError(w, err)
		return
	}
	respuesta.Exito(w, http.StatusOK, lista(ds, nuevoDetalle))
}

func (m *Manejador) crearDetalle(w http.ResponseWriter, r *http.Request) {
	var p DetallePeticion
	if !leerJSON(w, r, &p) {
		return
	}
	d, err := m.Servicio.AgregarDetalle(quien(r), nutricion.DetalleNutricional{IdPlanNutricional: p.IdPlanNutricional,
		TipoAlimento: p.TipoAlimento, Cantidad: p.Cantidad, Frecuencia: p.Frecuencia, Suplementos: p.Suplementos})
	if err != nil {
		responderError(w, err)
		return
	}
	respuesta.Exito(w, http.StatusCreated, nuevoDetalle(d))
}

func (m *Manejador) listarCitas(w http.ResponseWriter, r *http.Request) {
	cs, err := m.Clinica.CitasPara(quien(r))
	if err != nil {
		responderError(w, err)
		return
	}
	respuesta.Exito(w, http.StatusOK, lista(cs, nuevaCita))
}

func (m *Manejador) crearCita(w http.ResponseWriter, r *http.Request) {
	var p CitaPeticion
	if !leerJSON(w, r, &p) {
		return
	}
	c, err := m.Clinica.AgendarCita(quien(r), nutricion.Cita{IdMascota: p.IdMascota, Fecha: p.Fecha, Motivo: p.Motivo})
	if err != nil {
		responderError(w, err)
		return
	}
	respuesta.Exito(w, http.StatusCreated, nuevaCita(c))
}
