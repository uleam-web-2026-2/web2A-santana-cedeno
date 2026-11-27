package nutricion

// Aviso representa una notificación sobre un cambio de estado.
type Aviso struct {
	Tipo   string `json:"tipo"`
	ID     uint   `json:"id"`
	Estado string `json:"estado"`
}

// Avisador permite enviar un aviso a un usuario específico.
type Avisador interface {
	Enviar(quien string, av Aviso)
}
