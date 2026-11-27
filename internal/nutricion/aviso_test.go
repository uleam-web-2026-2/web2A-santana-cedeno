package nutricion

import "testing"

// avisadorFalso registra los avisos enviados durante las pruebas.
type avisadorFalso struct {
	quien  []string
	avisos []Aviso
}

func (a *avisadorFalso) Enviar(quien string, av Aviso) {
	a.quien = append(a.quien, quien)
	a.avisos = append(a.avisos, av)
}

// repositorioMascotasFalso simula la consulta de mascotas.
type repositorioMascotasFalso struct {
	mascota Mascota
}

func (r *repositorioMascotasFalso) ObtenerMascota(id uint) (Mascota, error) {
	if r.mascota.ID != id {
		return Mascota{}, ErrMascotaNoEncontrada
	}
	return r.mascota, nil
}

func (r *repositorioMascotasFalso) CrearMascota(mascota *Mascota) error {
	return nil
}

func (r *repositorioMascotasFalso) ListarMascotasPorUsuario(usuarioID uint) ([]Mascota, error) {
	return []Mascota{r.mascota}, nil
}

// Comprueba que se envíe un aviso al propietario después de cambiar el estado.
func TestCambiarEstadoEnviaAviso(t *testing.T) {
	planes := map[uint]PlanNutricional{
		7: {
			ID:        7,
			IdUsuario: 42,
			IdMascota: 3,
			Estado:    "pendiente",
		},
	}

	repo := NuevoRepositorioMemoria(planes)
	av := &avisadorFalso{}

	s := NuevoServicioPlanes(repo)
	s.AvisarCon(av)

	_, err := s.CambiarEstado(7, "activo")
	if err != nil {
		t.Fatal(err)
	}

	if len(av.avisos) != 1 {
		t.Fatalf("se esperaba 1 aviso, se recibieron %d", len(av.avisos))
	}

	if av.quien[0] != "42" {
		t.Fatalf("se esperaba identificar al propietario 42, se recibió %s", av.quien[0])
	}

	if av.avisos[0].ID != 7 {
		t.Fatalf("se esperaba el plan 7, se recibió %d", av.avisos[0].ID)
	}

	if av.avisos[0].Estado != "activo" {
		t.Fatalf("se esperaba estado activo, se recibió %s", av.avisos[0].Estado)
	}

	if av.avisos[0].Tipo != "estado_cambiado" {
		t.Fatalf("tipo de aviso incorrecto: %s", av.avisos[0].Tipo)
	}
}

// Comprueba que una transición prohibida no envíe avisos.
func TestTransicionProhibidaNoEnviaAviso(t *testing.T) {
	planes := map[uint]PlanNutricional{
		7: {
			ID:        7,
			IdUsuario: 42,
			IdMascota: 3,
			Estado:    "pendiente",
		},
	}

	repo := NuevoRepositorioMemoria(planes)
	av := &avisadorFalso{}

	s := NuevoServicioPlanes(repo)
	s.AvisarCon(av)

	_, err := s.CambiarEstado(7, "finalizado")
	if err == nil {
		t.Fatal("se esperaba un error por transición prohibida")
	}

	if len(av.avisos) != 0 {
		t.Fatalf("no se esperaba ningún aviso, se recibieron %d", len(av.avisos))
	}
}
