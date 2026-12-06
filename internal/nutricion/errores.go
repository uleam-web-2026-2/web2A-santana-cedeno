package nutricion

import "errors"

// Los errores del negocio. Cada puerta (HTTP, MCP, la cola) los traduce a
// su manera: transporte a 403/404/422, herramientas a «403: …».
var (
	ErrEstadoInvalido        = errors.New("estado solicitado no permitido")
	ErrTransicionNoPermitida = errors.New("transición de estado no permitida")
	// ErrDatosInvalidos: falta un campo o no tiene sentido (422).
	ErrDatosInvalidos = errors.New("datos inválidos")
	// ErrNoEsSuyo: el registro existe, pero es de otra persona (403).
	ErrNoEsSuyo = errors.New("el registro no es suyo")
	// ErrSinPermiso: su rol no puede hacer esto (403).
	ErrSinPermiso = errors.New("sin permiso")
	// ErrNoEncontrado: para mascotas, detalles y citas (404).
	ErrNoEncontrado = errors.New("no encontrado")
)
