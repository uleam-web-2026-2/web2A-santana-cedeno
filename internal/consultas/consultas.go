// Package consultas es la puerta GraphQL de los reportes del veterinario.
// Como transporte y herramientas, llama a los servicios y nunca a la base.
package consultas

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	graphql "github.com/graph-gophers/graphql-go"
	"github.com/graph-gophers/graphql-go/relay"

	"mesa-ayuda/internal/nutricion"
	"mesa-ayuda/internal/respuesta"
	"mesa-ayuda/internal/sesion"
)

//go:embed esquema.graphql
var Esquema string

// ProfundidadMaxima: una consulta más honda que esto se rechaza antes de
// ejecutarse. El ciclo Plan.mascota → Mascota.planes → … no puede crecer
// sin límite.
const ProfundidadMaxima = 6

// Raiz tiene los servicios que usan los resolvedores.
type Raiz struct {
	Reportes       *nutricion.ServicioReportes
	ServicioPlanes *nutricion.ServicioPlanes
	Clinica        *nutricion.ServicioClinica
}

// Manejador arma el esquema (falla al arrancar si no calza con los
// resolvedores) y devuelve el http.Handler de /graphql.
func Manejador(r *Raiz) http.Handler {
	esquema := graphql.MustParseSchema(Esquema, r,
		graphql.MaxDepth(ProfundidadMaxima),
		graphql.UseFieldResolvers(),
	)
	return conConsulta(&relay.Handler{Schema: esquema})
}

// quien sale de la sesión que dejó el guardia en el contexto.
func quien(ctx context.Context) nutricion.Quien {
	s, _ := sesion.SesionDesdeContexto(ctx)
	return nutricion.Quien{Nombre: s.Nombre, Administra: s.Administra()}
}

// soloVeterinario: GraphQL es de los reportes. La regla también vive en el
// servicio de reportes; aquí se repite para planes y mascotas.
func soloVeterinario(ctx context.Context) (nutricion.Quien, error) {
	q := quien(ctx)
	if !q.Administra {
		return q, errors.New("403: los reportes son del veterinario")
	}
	return q, nil
}

type Conteo struct {
	Estado   string
	Cantidad int32
}

type Venta struct {
	Medio        string
	Estado       string
	Cantidad     int32
	MontoCobrado int32
}

type FilaEmbudo struct {
	Origen      string
	Llegaron    int32
	Registrados int32
	ConCupon    int32
}

func (r *Raiz) PlanesPorEstado(ctx context.Context) ([]Conteo, error) {
	lista, err := r.Reportes.PlanesPorEstado(quien(ctx))
	if err != nil {
		return nil, traducir(err)
	}
	salida := make([]Conteo, 0, len(lista))
	for _, c := range lista {
		salida = append(salida, Conteo{c.Estado, int32(c.Cantidad)})
	}
	return salida, nil
}

func (r *Raiz) VentasPorEstado(ctx context.Context) ([]Venta, error) {
	lista, err := r.Reportes.VentasPorEstado(quien(ctx))
	if err != nil {
		return nil, traducir(err)
	}
	salida := make([]Venta, 0, len(lista))
	for _, v := range lista {
		medio := v.Medio
		if medio == "" {
			medio = nutricion.MedioTarjeta // los pagos de antes del cambio
		}
		salida = append(salida, Venta{medio, v.Estado, int32(v.Cantidad), int32(v.MontoCobrado)})
	}
	return salida, nil
}

func (r *Raiz) Embudo(ctx context.Context) ([]FilaEmbudo, error) {
	lista, err := r.Reportes.Embudo(quien(ctx))
	if err != nil {
		return nil, traducir(err)
	}
	salida := make([]FilaEmbudo, 0, len(lista))
	for _, f := range lista {
		salida = append(salida, FilaEmbudo{f.Origen, int32(f.Llegaron), int32(f.Registrados), int32(f.ConCupon)})
	}
	return salida, nil
}

func (r *Raiz) Planes(ctx context.Context, args struct{ Estado *string }) ([]*Plan, error) {
	q, err := soloVeterinario(ctx)
	if err != nil {
		return nil, err
	}
	estado := ""
	if args.Estado != nil {
		estado = *args.Estado
	}
	lista, err := r.ServicioPlanes.ListarPara(q, estado)
	if err != nil {
		return nil, traducir(err)
	}
	return r.envolverPlanes(lista), nil
}

func (r *Raiz) Mascota(ctx context.Context, args struct{ ID graphql.ID }) (*Mascota, error) {
	q, err := soloVeterinario(ctx)
	if err != nil {
		return nil, err
	}
	id, err := strconv.ParseUint(string(args.ID), 10, 64)
	if err != nil {
		return nil, errors.New("422: el id de la mascota es un número")
	}
	m, err := r.Clinica.MascotaPara(q, uint(id))
	if errors.Is(err, nutricion.ErrNoEncontrado) {
		return nil, nil
	}
	if err != nil {
		return nil, traducir(err)
	}
	return &Mascota{m: m, raiz: r}, nil
}

func (r *Raiz) envolverPlanes(lista []nutricion.PlanNutricional) []*Plan {
	salida := make([]*Plan, 0, len(lista))
	for _, p := range lista {
		salida = append(salida, &Plan{p: p, raiz: r})
	}
	return salida
}

// Plan y Mascota resuelven sus campos con métodos: así pueden seguir el
// ciclo (Plan.mascota, Mascota.planes).
type Plan struct {
	p    nutricion.PlanNutricional
	raiz *Raiz
}

func (p *Plan) ID() graphql.ID      { return graphql.ID(strconv.FormatUint(uint64(p.p.ID), 10)) }
func (p *Plan) Estado() string      { return p.p.Estado }
func (p *Plan) Descripcion() string { return p.p.Descripcion }
func (p *Plan) Dueno() string       { return p.p.Dueno }

func (p *Plan) Mascota(ctx context.Context) (*Mascota, error) {
	return p.raiz.Mascota(ctx, struct{ ID graphql.ID }{graphql.ID(strconv.FormatUint(uint64(p.p.IdMascota), 10))})
}

type Mascota struct {
	m    nutricion.Mascota
	raiz *Raiz
}

func (m *Mascota) ID() graphql.ID  { return graphql.ID(strconv.FormatUint(uint64(m.m.ID), 10)) }
func (m *Mascota) Nombre() string  { return m.m.Nombre }
func (m *Mascota) Especie() string { return m.m.Especie }
func (m *Mascota) Dueno() string   { return m.m.Dueno }

func (m *Mascota) Planes(ctx context.Context) ([]*Plan, error) {
	q, err := soloVeterinario(ctx)
	if err != nil {
		return nil, err
	}
	lista, err := m.raiz.ServicioPlanes.ListarPara(q, "")
	if err != nil {
		return nil, traducir(err)
	}
	var suyos []nutricion.PlanNutricional
	for _, p := range lista {
		if p.IdMascota == m.m.ID {
			suyos = append(suyos, p)
		}
	}
	return m.raiz.envolverPlanes(suyos), nil
}

// traducir: el mismo código que daría la API, sin detalles internos.
func traducir(err error) error {
	switch {
	case errors.Is(err, nutricion.ErrSinPermiso), errors.Is(err, nutricion.ErrNoEsSuyo):
		return errors.New("403: " + err.Error())
	case errors.Is(err, nutricion.ErrDatosInvalidos), errors.Is(err, nutricion.ErrEstadoInvalido):
		return errors.New("422: " + err.Error())
	default:
		return errors.New("500: no se pudo completar la consulta")
	}
}

// conConsulta rechaza con 400 un cuerpo que no trae «query» (por ejemplo,
// {}), con la misma forma de error que el resto de la API.
func conConsulta(siguiente http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cuerpo, err := io.ReadAll(io.LimitReader(r.Body, 1<<16))
		var pedido struct {
			Query string `json:"query"`
		}
		if err != nil || json.Unmarshal(cuerpo, &pedido) != nil || strings.TrimSpace(pedido.Query) == "" {
			respuesta.Error(w, http.StatusBadRequest, "consulta_invalida", "Envíe un JSON con la consulta en «query».")
			return
		}
		r.Body = io.NopCloser(bytes.NewReader(cuerpo))
		siguiente.ServeHTTP(w, r)
	})
}
