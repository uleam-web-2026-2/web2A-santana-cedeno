// Package herramientas es el servidor MCP: la puerta por la que un
// asistente de IA usa el negocio, con los permisos de la persona.
//
// Es otra puerta, como transporte: llama al servicio y nunca a la base.
// Por eso no importa gorm, database/sql ni el código de sqlc.
package herramientas

import (
	"context"
	"errors"
	"log/slog"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"mesa-ayuda/internal/nutricion"
	"mesa-ayuda/internal/sesion"
)

// Plan es lo que ve el asistente: lo mismo que el DTO de respuesta.
type Plan struct {
	ID          uint   `json:"id"`
	IdMascota   uint   `json:"id_mascota"`
	Estado      string `json:"estado"`
	Descripcion string `json:"descripcion"`
	FechaInicio string `json:"fecha_inicio"`
	FechaFin    string `json:"fecha_fin"`
	Dueno       string `json:"dueno"`
}

func dePlan(p nutricion.PlanNutricional) Plan {
	return Plan{ID: p.ID, IdMascota: p.IdMascota, Estado: p.Estado, Descripcion: p.Descripcion,
		FechaInicio: p.FechaInicio, FechaFin: p.FechaFin, Dueno: p.Dueno}
}

// Los parámetros de cada herramienta. La etiqueta jsonschema es la
// descripción que lee el asistente: está escrita para él.
type (
	FiltroPlanes struct {
		Estado string `json:"estado,omitempty" jsonschema:"opcional: pendiente, activo, pagado, finalizado o cancelado"`
	}
	ConID struct {
		ID uint `json:"id" jsonschema:"el número del plan nutricional"`
	}
	NuevoPlan struct {
		IdMascota   uint   `json:"id_mascota" jsonschema:"el número de la mascota de la persona"`
		Descripcion string `json:"descripcion" jsonschema:"el objetivo del plan en una oración, por ejemplo: bajar de peso de forma gradual"`
		FechaInicio string `json:"fecha_inicio,omitempty" jsonschema:"opcional: fecha de inicio AAAA-MM-DD"`
		FechaFin    string `json:"fecha_fin,omitempty" jsonschema:"opcional: fecha de fin AAAA-MM-DD"`
	}
	CambioDeEstado struct {
		ID     uint   `json:"id" jsonschema:"el número del plan nutricional"`
		Estado string `json:"estado" jsonschema:"el estado nuevo: activo, finalizado o cancelado (pagado solo lo pone un pago aprobado)"`
	}
	ListaDePlanes struct {
		Planes []Plan `json:"planes"`
	}
)

// Nuevo arma el servidor MCP con sus herramientas.
func Nuevo(s *nutricion.ServicioPlanes) *mcp.Server {
	srv := mcp.NewServer(&mcp.Implementation{Name: "nutricion-mascotas", Version: "1.0.0"}, nil)

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "mis_planes",
		Description: "Lista los planes nutricionales que la persona puede ver: los de sus mascotas, o todos si es veterinario.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in FiltroPlanes) (*mcp.CallToolResult, ListaDePlanes, error) {
		q := quien(req)
		lista, err := s.ListarPara(q, in.Estado)
		salida := ListaDePlanes{Planes: []Plan{}}
		for _, p := range lista {
			salida.Planes = append(salida.Planes, dePlan(p))
		}
		return nil, salida, registrar("mis_planes", q, err)
	})

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "ver_plan",
		Description: "Muestra un plan nutricional por su número, si la persona lo puede ver.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in ConID) (*mcp.CallToolResult, Plan, error) {
		q := quien(req)
		p, err := s.VerPara(q, in.ID)
		return nil, dePlan(p), registrar("ver_plan", q, err)
	})

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "crear_plan",
		Description: "Crea un plan nutricional a nombre de la persona. Queda pendiente hasta que un veterinario lo active.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in NuevoPlan) (*mcp.CallToolResult, Plan, error) {
		q := quien(req)
		p, err := s.CrearPor(q, nutricion.PlanNutricional{IdMascota: in.IdMascota, Descripcion: in.Descripcion,
			FechaInicio: in.FechaInicio, FechaFin: in.FechaFin})
		return nil, dePlan(p), registrar("crear_plan", q, err)
	})

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "cambiar_estado",
		Description: "Cambia el estado de un plan nutricional (activar, finalizar o cancelar). Solo el veterinario.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in CambioDeEstado) (*mcp.CallToolResult, Plan, error) {
		q := quien(req)
		p, err := s.CambiarEstadoPor(q, in.ID, in.Estado)
		return nil, dePlan(p), registrar("cambiar_estado", q, err)
	})

	return srv
}

// quien sale del token que revisó el guardia (ver puerta.go). Lo mismo
// que hace transporte con la sesión: el asistente es la persona, nunca más.
func quien(req *mcp.CallToolRequest) nutricion.Quien {
	s, _ := req.Extra.TokenInfo.Extra["sesion"].(sesion.Sesion)
	return nutricion.Quien{Nombre: s.Nombre, Administra: s.Administra()}
}

// registrar deja constancia de lo que hizo la IA, para quién y con qué
// resultado, y traduce el error del negocio a un mensaje con el mismo
// código que daría la API. Nunca se registra el token.
func registrar(herramienta string, q nutricion.Quien, err error) error {
	resultado := "ok"
	if err != nil {
		resultado = err.Error()
	}
	slog.Info("mcp", "herramienta", herramienta, "usuario", q.Nombre, "resultado", resultado)
	switch {
	case err == nil:
		return nil
	case errors.Is(err, nutricion.ErrSinPermiso), errors.Is(err, nutricion.ErrNoEsSuyo):
		return errors.New("403: " + err.Error())
	case errors.Is(err, nutricion.ErrPlanNoEncontrado), errors.Is(err, nutricion.ErrNoEncontrado):
		return errors.New("404: " + err.Error())
	case errors.Is(err, nutricion.ErrDatosInvalidos), errors.Is(err, nutricion.ErrEstadoInvalido),
		errors.Is(err, nutricion.ErrTransicionNoPermitida):
		return errors.New("422: " + err.Error())
	default:
		return errors.New("500: no se pudo completar la operación")
	}
}
