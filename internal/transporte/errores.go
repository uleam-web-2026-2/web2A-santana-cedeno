package transporte

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"mesa-ayuda/internal/cuentas"
	"mesa-ayuda/internal/nutricion"
	"mesa-ayuda/internal/respuesta"
	"mesa-ayuda/internal/sesion"
)

// quien arma, desde la sesión del token, a la persona como la ve el negocio.
// Es lo mismo que hace internal/herramientas para MCP.
func quien(r *http.Request) nutricion.Quien {
	s, _ := sesion.SesionDesdeContexto(r.Context())
	return nutricion.Quien{Nombre: s.Nombre, Administra: s.Administra()}
}

func leerID(r *http.Request) (uint, bool) {
	id, err := strconv.ParseUint(chi.URLParam(r, "id"), 10, 64)
	return uint(id), err == nil && id > 0
}

func idInvalido(w http.ResponseWriter) {
	respuesta.Error(w, http.StatusBadRequest, "id_invalido", "El número del registro no es válido.")
}

// leerJSON lee el cuerpo; si no es JSON válido responde 400 y devuelve false.
func leerJSON(w http.ResponseWriter, r *http.Request, destino any) bool {
	if err := json.NewDecoder(r.Body).Decode(destino); err != nil {
		respuesta.Error(w, http.StatusBadRequest, "json_invalido", "El cuerpo no es JSON válido.")
		return false
	}
	return true
}

// responderError traduce los errores del negocio a códigos HTTP, con un
// mensaje que la persona entiende. El detalle técnico va al registro.
func responderError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, nutricion.ErrEstadoInvalido):
		respuesta.Error(w, http.StatusUnprocessableEntity, "estado_invalido", "Ese estado no existe para un plan.")
	case errors.Is(err, nutricion.ErrTransicionNoPermitida):
		respuesta.Error(w, http.StatusUnprocessableEntity, "transicion_no_permitida", err.Error())
	case errors.Is(err, nutricion.ErrDatosInvalidos), errors.Is(err, cuentas.ErrDatosInvalidos):
		respuesta.Error(w, http.StatusUnprocessableEntity, "datos_invalidos", err.Error())
	case errors.Is(err, nutricion.ErrSinPermiso):
		respuesta.Error(w, http.StatusForbidden, "rol_no_autorizado", "Su rol no puede hacer esta operación.")
	case errors.Is(err, nutricion.ErrNoEsSuyo):
		respuesta.Error(w, http.StatusForbidden, "no_es_suyo", "Ese registro es de otra persona.")
	case errors.Is(err, nutricion.ErrPlanNoEncontrado):
		respuesta.Error(w, http.StatusNotFound, "plan_no_encontrado", "No existe ese plan nutricional.")
	case errors.Is(err, nutricion.ErrNoEncontrado):
		respuesta.Error(w, http.StatusNotFound, "no_encontrado", "No existe ese registro.")
	case errors.Is(err, nutricion.ErrPagoEnCurso):
		respuesta.Error(w, http.StatusConflict, "pago_en_curso", "Este plan ya tiene un pago pendiente o aprobado.")
	case errors.Is(err, nutricion.ErrPagoAnulado):
		respuesta.Error(w, http.StatusConflict, "pago_anulado", "Ese pago ya no vale: el plan se canceló.")
	case errors.Is(err, nutricion.ErrPagoVencido):
		respuesta.Error(w, http.StatusConflict, "pago_vencido", "Ese pago se venció: nadie lo confirmó a tiempo. El plan se puede pagar otra vez.")
	case errors.Is(err, nutricion.ErrNadaPorConfirmar):
		respuesta.Error(w, http.StatusConflict, "nada_por_confirmar", "Este plan no tiene un pago por confirmar.")
	case errors.Is(err, nutricion.ErrSinPagos):
		respuesta.Error(w, http.StatusNotFound, "sin_pagos", "Este plan todavía no tiene pagos.")
	case errors.Is(err, cuentas.ErrYaExiste):
		respuesta.Error(w, http.StatusConflict, "cuenta_existente", "Ya existe una cuenta con ese nombre o correo.")
	default:
		slog.Error("error interno", "error", err.Error())
		respuesta.Error(w, http.StatusInternalServerError, "error_interno", "No pudimos completar la operación. Intente de nuevo en un momento.")
	}
}
