package nutricion

import (
	"encoding/json"
	"net/http"

	"mesa-ayuda/internal/respuesta"
	"mesa-ayuda/internal/sesion"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

type Manejador struct {
	DB                  *gorm.DB
	Tokens              *sesion.Tokens
	Planes              map[uint]PlanNutricional
	Servicio            *ServicioPlanes
	RepositorioMascotas RepositorioMascotas
}

func (m *Manejador) Rutas(r chi.Router, tokens *sesion.Tokens) {
	m.Tokens = tokens

	// Seleccionar el repositorio según exista o no una conexión a la base de datos.
	if m.DB != nil {
		m.RepositorioMascotas = NuevoRepositorioGORM(m.DB)
	}

	if m.Servicio == nil {
		var repositorio RepositorioPlanes

		if m.DB != nil {
			repositorio = NuevoRepositorioGORM(m.DB)
		} else {
			repositorio = NuevoRepositorioMemoria(m.Planes)
		}

		m.Servicio = NuevoServicioPlanes(repositorio)
	}

	if m.RepositorioMascotas != nil {
		m.Servicio.ConfigurarRepositorioMascotas(m.RepositorioMascotas)
	}

	r.Group(func(r chi.Router) {
		r.Use(sesion.Guardia(tokens))

		r.Get("/mascotas", m.listarMascotas)
		r.Post("/mascotas", m.crearMascota)

		r.Get("/planes/{id}", m.verPlan)
		r.Post("/planes", m.crearPlan)
		r.With(sesion.RequiereRol(sesion.RolVeterinario)).
			Patch("/planes/{id}", m.cambiarEstado)

		r.Post("/detalles", m.crearDetalle)
		r.Post("/citas", m.crearCita)
	})
}

func (m *Manejador) listarMascotas(w http.ResponseWriter, r *http.Request) {
	sesionActual, ok := sesion.SesionDesdeContexto(r.Context())
	if !ok {
		respuesta.Error(w, http.StatusUnauthorized, "no_autorizado", "sesión requerida")
		return
	}

	if m.RepositorioMascotas == nil {
		respuesta.Error(w, http.StatusInternalServerError, "repositorio_no_configurado", "no se configuró el repositorio de mascotas")
		return
	}

	mascotas, err := m.RepositorioMascotas.ListarMascotasPorUsuario(sesionActual.UsuarioID)
	if err != nil {
		respuesta.Error(w, http.StatusInternalServerError, "error_listar_mascotas", "no se pudieron consultar las mascotas")
		return
	}

	respuesta.Exito(w, http.StatusOK, mascotas)
}

func (m *Manejador) crearMascota(w http.ResponseWriter, r *http.Request) {
	sesionActual, ok := sesion.SesionDesdeContexto(r.Context())
	if !ok {
		respuesta.Error(w, http.StatusUnauthorized, "no_autorizado", "sesión requerida")
		return
	}

	if m.RepositorioMascotas == nil {
		respuesta.Error(w, http.StatusInternalServerError, "repositorio_no_configurado", "no se configuró el repositorio de mascotas")
		return
	}

	var mascota Mascota

	if err := json.NewDecoder(r.Body).Decode(&mascota); err != nil {
		respuesta.Error(w, http.StatusBadRequest, "json_invalido", "el cuerpo no es JSON válido")
		return
	}

	// El propietario siempre se obtiene del token, nunca del JSON.
	mascota.IdUsuario = sesionActual.UsuarioID
	mascota.ID = 0

	if err := m.RepositorioMascotas.CrearMascota(&mascota); err != nil {
		respuesta.Error(w, http.StatusInternalServerError, "error_crear_mascota", "no se pudo crear la mascota")
		return
	}

	respuesta.Exito(w, http.StatusCreated, mascota)
}

func (m *Manejador) verPlan(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("verPlan OK"))
}

func (m *Manejador) crearPlan(w http.ResponseWriter, r *http.Request) {
	sesionActual, ok := sesion.SesionDesdeContexto(r.Context())
	if !ok {
		respuesta.Error(w, http.StatusUnauthorized, "no_autorizado", "sesión requerida")
		return
	}

	if m.RepositorioMascotas == nil {
		respuesta.Error(w, http.StatusInternalServerError, "repositorio_no_configurado", "no se configuró el repositorio de mascotas")
		return
	}

	var pedido PlanNutricionalPeticion

	if err := json.NewDecoder(r.Body).Decode(&pedido); err != nil {
		respuesta.Error(w, http.StatusBadRequest, "json_invalido", "el cuerpo no es JSON válido")
		return
	}

	// Comprobar que la mascota pertenece al usuario autenticado.
	mascota, err := m.RepositorioMascotas.ObtenerMascota(pedido.IdMascota)
	if err != nil {
		respuesta.Error(w, http.StatusNotFound, "mascota_no_encontrada", "no se encontró la mascota")
		return
	}

	if mascota.IdUsuario != sesionActual.UsuarioID {
		respuesta.Error(w, http.StatusForbidden, "sin_permiso", "no puedes crear un plan para una mascota que no te pertenece")
		return
	}

	// El dueño del plan se obtiene del token, nunca del cuerpo de la petición.
	plan := pedido.aEntidad()
	plan.IdUsuario = sesionActual.UsuarioID

	creado, err := m.Servicio.Crear(plan)
	if err != nil {
		respuesta.Error(w, http.StatusInternalServerError, "error_crear_plan", "no se pudo crear el plan nutricional")
		return
	}

	respuesta.Exito(w, http.StatusCreated, nuevaRespuesta(creado))
}

func (m *Manejador) crearDetalle(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("crearDetalle OK"))
}

func (m *Manejador) crearCita(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("crearCita OK"))
}
