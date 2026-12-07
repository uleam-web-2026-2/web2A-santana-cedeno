package transporte

import (
	"time"

	"mesa-ayuda/internal/nutricion"
)

// Los DTO: lo que entra y sale por HTTP. Las entidades del negocio no
// llevan etiquetas json; así un campo interno nunca se filtra.

type PlanNutricionalPeticion struct {
	IdMascota   uint   `json:"id_mascota"`
	Descripcion string `json:"descripcion"`
	FechaInicio string `json:"fecha_inicio"`
	FechaFin    string `json:"fecha_fin"`
}

func (p PlanNutricionalPeticion) aEntidad() nutricion.PlanNutricional {
	return nutricion.PlanNutricional{
		IdMascota:   p.IdMascota,
		Descripcion: p.Descripcion,
		FechaInicio: p.FechaInicio,
		FechaFin:    p.FechaFin,
	}
}

type PlanNutricionalRespuesta struct {
	ID          uint   `json:"id"`
	IdMascota   uint   `json:"id_mascota"`
	Estado      string `json:"estado"`
	Descripcion string `json:"descripcion"`
	FechaInicio string `json:"fecha_inicio"`
	FechaFin    string `json:"fecha_fin"`
	Dueno       string `json:"dueno"`
}

func nuevaRespuesta(p nutricion.PlanNutricional) PlanNutricionalRespuesta {
	return PlanNutricionalRespuesta{
		ID:          p.ID,
		IdMascota:   p.IdMascota,
		Estado:      p.Estado,
		Descripcion: p.Descripcion,
		FechaInicio: p.FechaInicio,
		FechaFin:    p.FechaFin,
		Dueno:       p.Dueno,
	}
}

type MascotaPeticion struct {
	Nombre      string `json:"nombre"`
	Especie     string `json:"especie"`
	Raza        string `json:"raza"`
	Peso        string `json:"peso"`
	EstadoSalud string `json:"estado_salud"`
}

type MascotaRespuesta struct {
	ID          uint   `json:"id"`
	Nombre      string `json:"nombre"`
	Especie     string `json:"especie"`
	Raza        string `json:"raza"`
	Peso        string `json:"peso"`
	EstadoSalud string `json:"estado_salud"`
	Dueno       string `json:"dueno"`
}

func nuevaMascota(m nutricion.Mascota) MascotaRespuesta {
	return MascotaRespuesta{ID: m.ID, Nombre: m.Nombre, Especie: m.Especie, Raza: m.Raza,
		Peso: m.Peso, EstadoSalud: m.EstadoSalud, Dueno: m.Dueno}
}

type DetallePeticion struct {
	IdPlanNutricional uint   `json:"id_plan_nutricional"`
	TipoAlimento      string `json:"tipo_alimento"`
	Cantidad          string `json:"cantidad"`
	Frecuencia        string `json:"frecuencia"`
	Suplementos       string `json:"suplementos"`
}

type DetalleRespuesta struct {
	ID                uint   `json:"id"`
	IdPlanNutricional uint   `json:"id_plan_nutricional"`
	TipoAlimento      string `json:"tipo_alimento"`
	Cantidad          string `json:"cantidad"`
	Frecuencia        string `json:"frecuencia"`
	Suplementos       string `json:"suplementos"`
}

func nuevoDetalle(d nutricion.DetalleNutricional) DetalleRespuesta {
	return DetalleRespuesta{ID: d.ID, IdPlanNutricional: d.IdPlanNutricional, TipoAlimento: d.TipoAlimento,
		Cantidad: d.Cantidad, Frecuencia: d.Frecuencia, Suplementos: d.Suplementos}
}

type CitaPeticion struct {
	IdMascota uint   `json:"id_mascota"`
	Fecha     string `json:"fecha"`
	Motivo    string `json:"motivo"`
}

type CitaRespuesta struct {
	ID        uint   `json:"id"`
	IdMascota uint   `json:"id_mascota"`
	Fecha     string `json:"fecha"`
	Motivo    string `json:"motivo"`
	Dueno     string `json:"dueno"`
}

func nuevaCita(c nutricion.Cita) CitaRespuesta {
	return CitaRespuesta{ID: c.ID, IdMascota: c.IdMascota, Fecha: c.Fecha, Motivo: c.Motivo, Dueno: c.Dueno}
}

// PagoPeticion: lo que manda el formulario «Pago de prueba».
type PagoPeticion struct {
	Medio   string `json:"medio"` // tarjeta (si no viene), deuna o efectivo
	Tarjeta string `json:"tarjeta"`
	Cupon   string `json:"cupon"`
}

// ConfirmarPeticion: lo que manda el veterinario al confirmar un pago. DeUna
// lleva el número de comprobante; en efectivo no hay y el cuerpo puede venir vacío.
type ConfirmarPeticion struct {
	Comprobante string `json:"comprobante"`
}

// PagoRespuesta: lo que el cliente necesita para mostrar el pago.
type PagoRespuesta struct {
	PlanID       uint       `json:"plan_id"`
	Medio        string     `json:"medio"`
	Estado       string     `json:"estado"` // pendiente, por_confirmar, aprobado, rechazado, vencido o anulado
	Monto        int        `json:"monto"`  // centavos
	Cupon        string     `json:"cupon"`
	MontoCobrado int        `json:"monto_cobrado"`
	Motivo       string     `json:"motivo"`
	VenceEn      *time.Time `json:"vence_en,omitempty"`
	Comprobante  string     `json:"comprobante,omitempty"`
	Referencia   string     `json:"referencia,omitempty"` // solo DeUna
}

func nuevoPago(s nutricion.SolicitudPago) PagoRespuesta {
	medio := s.Medio
	if medio == "" {
		medio = nutricion.MedioTarjeta
	}
	return PagoRespuesta{PlanID: s.PlanID, Medio: medio, Estado: s.Estado, Monto: s.Monto,
		Cupon: s.Cupon, MontoCobrado: s.MontoCobrado, Motivo: s.Motivo, VenceEn: s.VenceEn,
		Comprobante: s.Comprobante, Referencia: s.Referencia}
}

func lista[T, R any](xs []T, f func(T) R) []R {
	salida := make([]R, 0, len(xs))
	for _, x := range xs {
		salida = append(salida, f(x))
	}
	return salida
}
