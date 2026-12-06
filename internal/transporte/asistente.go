package transporte

import (
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/httprate"

	"mesa-ayuda/internal/asistente"
	"mesa-ayuda/internal/respuesta"
	"mesa-ayuda/internal/sesion"
)

// Asistente atiende POST /planes/sugerir: la frase entra, el plan
// sugerido sale. No se guarda nada: la persona revisa la sugerencia y la
// confirma después con el POST /planes de siempre.
type Asistente struct {
	Asistente *asistente.Asistente
	Limite    int // llamadas por usuario y por hora (el hito pide 20 o menos)
}

func (m *Asistente) Rutas(r chi.Router, tokens *sesion.Tokens) {
	// El límite va DESPUÉS del guardia: cuenta por usuario, no por IP.
	porHora := httprate.Limit(m.Limite, time.Hour,
		httprate.WithKeyFuncs(porUsuario),
		httprate.WithLimitHandler(func(w http.ResponseWriter, r *http.Request) {
			respuesta.Error(w, http.StatusTooManyRequests, "limite_asistente",
				"Usó el asistente muchas veces en la última hora. Puede seguir llenando el formulario a mano.")
		}))
	r.With(sesion.Guardia(tokens), porHora).Post("/planes/sugerir", m.sugerir)
}

// porUsuario: a quién se le cuenta la llamada. Al usuario del token.
func porUsuario(r *http.Request) (string, error) {
	return quien(r).Nombre, nil
}

func (m *Asistente) sugerir(w http.ResponseWriter, r *http.Request) {
	var pedido struct {
		Texto string `json:"texto"`
	}
	if !leerJSON(w, r, &pedido) {
		return
	}
	inicio := time.Now()
	sug, err := m.Asistente.Sugerir(r.Context(), pedido.Texto, time.Now())
	slog.Info("ia", "usuario", quien(r).Nombre, "ms", time.Since(inicio).Milliseconds(), "resultado", resultado(err))
	switch {
	case err == nil:
		respuesta.Exito(w, http.StatusOK, sug)
	case errors.Is(err, asistente.ErrFraseInvalida):
		respuesta.Error(w, http.StatusUnprocessableEntity, "frase_invalida",
			"Cuéntenos de su mascota en menos de 400 letras.")
	case errors.Is(err, asistente.ErrNoEntendio):
		respuesta.Error(w, http.StatusUnprocessableEntity, "no_entendido",
			"No entendimos la frase. Pruebe con algo como «mi perro de 8 años, 30 kg, subió de peso», o llene el formulario.")
	case errors.Is(err, asistente.ErrNoDisponible):
		slog.Warn("ia no disponible", "detalle", err.Error()) // el detalle, al registro
		respuesta.Error(w, http.StatusServiceUnavailable, "asistente_no_disponible",
			"El asistente no está disponible en este momento. Puede llenar el formulario a mano.")
	default:
		responderError(w, err)
	}
}

func resultado(err error) string {
	if err == nil {
		return "ok"
	}
	return err.Error()
}
