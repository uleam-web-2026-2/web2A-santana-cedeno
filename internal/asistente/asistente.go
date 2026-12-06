// Package asistente es la función del negocio que usa un modelo: convierte
// lo que el dueño cuenta de su mascota («mi perro de 8 años subió de peso
// y es muy inquieto») en un plan nutricional sugerido, que la persona
// revisa antes de guardarlo con el POST /planes de siempre.
//
// No sabe qué proveedor hay detrás: habla con la interfaz Modelo.
package asistente

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Modelo es lo único que el negocio sabe de la IA: recibe las
// instrucciones y el texto, y devuelve el texto que respondió.
// Cada proveedor (Gemini, Groq) es un adaptador que la cumple.
type Modelo interface {
	Completar(ctx context.Context, instrucciones, texto string) (string, error)
}

var (
	ErrNoEntendio    = errors.New("no se entendió la frase")
	ErrNoDisponible  = errors.New("el asistente no está disponible")
	ErrFraseInvalida = errors.New("la frase está vacía o es muy larga")
)

// Ecuador continental: UTC-5, sin horario de verano. Fija, porque la
// imagen distroless no trae la base de zonas horarias.
var hora = time.FixedZone("Ecuador", -5*60*60)

// MaxLetras: lo más largo que puede ser la frase.
const MaxLetras = 400

// Sugerencia es lo que la persona ve en el formulario, para confirmar.
type Sugerencia struct {
	Descripcion  string `json:"descripcion"`
	TipoAlimento string `json:"tipo_alimento"`
	Cantidad     string `json:"cantidad"`
	Frecuencia   string `json:"frecuencia"`
	FechaInicio  string `json:"fecha_inicio"` // AAAA-MM-DD, hoy en Ecuador
	Aviso        string `json:"aviso"`
}

// AvisoVeterinario va en toda sugerencia: la IA no reemplaza la consulta.
const AvisoVeterinario = "Sugerencia automática: un veterinario revisa el plan antes de activarlo."

type Asistente struct {
	modelo Modelo
	espera time.Duration // cuánto se espera al modelo, como máximo
}

func Nuevo(m Modelo, espera time.Duration) *Asistente {
	return &Asistente{modelo: m, espera: espera}
}

// Sugerir pide al modelo el plan que describe la frase. ahora es la hora
// de la petición: el plan empieza hoy (en Ecuador).
func (a *Asistente) Sugerir(ctx context.Context, frase string, ahora time.Time) (Sugerencia, error) {
	frase = strings.TrimSpace(frase)
	if frase == "" || len([]rune(frase)) > MaxLetras {
		return Sugerencia{}, ErrFraseInvalida
	}
	// El tiempo límite: si el modelo tarda más, se corta y se responde igual.
	ctx, cancelar := context.WithTimeout(ctx, a.espera)
	defer cancelar()
	// Al modelo va solo la frase: ni el nombre ni el correo de la persona.
	texto, err := a.modelo.Completar(ctx, Instrucciones, frase)
	if err != nil {
		return Sugerencia{}, fmt.Errorf("%w: %v", ErrNoDisponible, err)
	}
	return leer(texto, ahora.In(hora))
}

// Instrucciones: lo que el modelo sabe del negocio. Es fijo: no lleva
// datos de la persona.
const Instrucciones = `Eres el asistente de una clínica veterinaria en Ecuador que arma planes nutricionales para mascotas.
El dueño describe a su mascota (especie, edad, peso, salud, actividad). Propón un plan de alimentación sencillo y prudente.
No diagnostiques enfermedades ni recetes medicamentos. Si la frase no habla de una mascota o de su alimentación, no la entiendas.
Responde solo un objeto JSON con estas claves:
"entendido": true si la frase describe una mascota y su alimentación, false si no;
"descripcion": el objetivo del plan en una oración, de 10 a 160 letras (por ejemplo, "Bajar de peso de forma gradual con porciones medidas");
"tipo_alimento": el alimento principal, de 3 a 60 letras;
"cantidad": cuánto por comida, con unidad, de 1 a 40 letras (por ejemplo, "150 g");
"frecuencia": cada cuánto, de 3 a 40 letras (por ejemplo, "2 veces al día").`

// leer revisa lo que respondió el modelo. Lo que dice el modelo no se cree
// sin revisar: puede responder vacío, larguísimo o con otra forma.
func leer(texto string, ahora time.Time) (Sugerencia, error) {
	// Algunos modelos envuelven el JSON en ```json … ```: se toma lo de adentro.
	if i, j := strings.Index(texto, "{"), strings.LastIndex(texto, "}"); i >= 0 && j > i {
		texto = texto[i : j+1]
	}
	var r struct {
		Entendido    bool   `json:"entendido"`
		Descripcion  string `json:"descripcion"`
		TipoAlimento string `json:"tipo_alimento"`
		Cantidad     string `json:"cantidad"`
		Frecuencia   string `json:"frecuencia"`
	}
	if err := json.Unmarshal([]byte(texto), &r); err != nil || !r.Entendido {
		return Sugerencia{}, ErrNoEntendio
	}
	s := Sugerencia{
		Descripcion:  strings.TrimSpace(r.Descripcion),
		TipoAlimento: strings.TrimSpace(r.TipoAlimento),
		Cantidad:     strings.TrimSpace(r.Cantidad),
		Frecuencia:   strings.TrimSpace(r.Frecuencia),
		FechaInicio:  ahora.Format("2006-01-02"),
		Aviso:        AvisoVeterinario,
	}
	if !entre(s.Descripcion, 10, 160) || !entre(s.TipoAlimento, 3, 60) ||
		!entre(s.Cantidad, 1, 40) || !entre(s.Frecuencia, 3, 40) {
		return Sugerencia{}, ErrNoEntendio
	}
	return s, nil
}

func entre(s string, min, max int) bool {
	n := len([]rune(s))
	return n >= min && n <= max
}
