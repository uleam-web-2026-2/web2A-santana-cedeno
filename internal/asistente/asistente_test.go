package asistente

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

// modeloFalso responde lo que se le diga, sin internet ni clave.
type modeloFalso struct {
	respuesta string
	err       error
	espera    time.Duration
	recibio   string
}

func (m *modeloFalso) Completar(ctx context.Context, _, texto string) (string, error) {
	m.recibio = texto
	if m.espera > 0 {
		select {
		case <-time.After(m.espera):
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}
	return m.respuesta, m.err
}

var ahora = time.Date(2026, 12, 5, 23, 30, 0, 0, time.UTC) // 18:30 en Ecuador

func TestSugiereUnPlan(t *testing.T) {
	m := &modeloFalso{respuesta: "```json\n" + `{"entendido": true, "descripcion": "Bajar de peso de forma gradual",
		"tipo_alimento": "Croquetas light", "cantidad": "150 g", "frecuencia": "2 veces al día"}` + "\n```"}
	s, err := Nuevo(m, time.Second).Sugerir(context.Background(), "  mi perro de 8 años subió de peso ", ahora)
	if err != nil {
		t.Fatal(err)
	}
	if s.TipoAlimento != "Croquetas light" || s.Cantidad != "150 g" || s.FechaInicio != "2026-12-05" || s.Aviso == "" {
		t.Fatalf("sugerencia: %+v", s)
	}
	if m.recibio != "mi perro de 8 años subió de peso" {
		t.Fatalf("al modelo va solo la frase, sin espacios: %q", m.recibio)
	}
}

func TestFraseVaciaOLarga(t *testing.T) {
	a := Nuevo(&modeloFalso{}, time.Second)
	for _, f := range []string{"   ", strings.Repeat("a", MaxLetras+1)} {
		if _, err := a.Sugerir(context.Background(), f, ahora); !errors.Is(err, ErrFraseInvalida) {
			t.Fatalf("se esperaba ErrFraseInvalida y llegó %v", err)
		}
	}
}

func TestNoEntendioOMalFormado(t *testing.T) {
	for _, r := range []string{
		`{"entendido": false}`,
		`no es JSON`,
		`{"entendido": true, "descripcion": "corta", "tipo_alimento": "pollo", "cantidad": "1", "frecuencia": "diario"}`,
		`{"entendido": true, "descripcion": "Una descripción suficiente", "tipo_alimento": "", "cantidad": "1", "frecuencia": "diario"}`,
	} {
		_, err := Nuevo(&modeloFalso{respuesta: r}, time.Second).Sugerir(context.Background(), "mi gato", ahora)
		if !errors.Is(err, ErrNoEntendio) {
			t.Fatalf("%s: se esperaba ErrNoEntendio y llegó %v", r, err)
		}
	}
}

func TestModeloCaidoOLento(t *testing.T) {
	caido := &modeloFalso{err: errors.New("respondió 503")}
	if _, err := Nuevo(caido, time.Second).Sugerir(context.Background(), "mi gato", ahora); !errors.Is(err, ErrNoDisponible) {
		t.Fatalf("caído: %v", err)
	}
	lento := &modeloFalso{espera: time.Second, respuesta: `{}`}
	inicio := time.Now()
	_, err := Nuevo(lento, 50*time.Millisecond).Sugerir(context.Background(), "mi gato", ahora)
	if !errors.Is(err, ErrNoDisponible) || time.Since(inicio) > 500*time.Millisecond {
		t.Fatalf("lento: tenía que cortarse a tiempo (%v, %v)", err, time.Since(inicio))
	}
}
