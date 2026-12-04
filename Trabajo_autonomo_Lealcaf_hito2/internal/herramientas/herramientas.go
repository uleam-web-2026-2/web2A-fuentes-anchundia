// Package herramientas adapta la guía 3: SDK oficial v1.8.0, mismo servicio,
// Streamable HTTP y permisos en el negocio. Nunca consulta la base.
package herramientas

import (
	"context"
	"errors"
	"fidelizacion/internal/fidelizacion"
	"github.com/modelcontextprotocol/go-sdk/auth"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"log/slog"
	"net/http"
	"strconv"
)

type Negocio interface {
	PuntosPara(fidelizacion.Quien) (fidelizacion.ConsultaPuntos, error)
	ListarRecompensas() ([]fidelizacion.Recompensa, error)
	VerCanjePara(fidelizacion.Quien, uint) (fidelizacion.Canje, error)
	SolicitarCanjePor(fidelizacion.Quien, fidelizacion.EntradaCanje) (fidelizacion.Canje, error)
	CambiarEstadoCanjePor(fidelizacion.Quien, uint, string) (fidelizacion.Canje, error)
}
type Tokens interface {
	ValidarToken(string) (fidelizacion.Identidad, error)
}
type Consulta struct {
	Detalle bool `json:"detalle,omitempty" jsonschema:"opcional; devuelve el saldo disponible"`
}
type ConID struct {
	ID uint `json:"id" jsonschema:"número del canje que quieres consultar"`
}
type NuevoCanje struct {
	RecompensaID uint `json:"recompensa_id" jsonschema:"identificador del catálogo real de recompensas"`
	SucursalID   uint `json:"sucursal_id" jsonschema:"identificador de una sucursal activa"`
}
type Cambio struct {
	ID     uint   `json:"id" jsonschema:"número del canje solicitado"`
	Estado string `json:"estado" jsonschema:"confirmado o cancelado; solo administración"`
}
type Saldo struct {
	Puntos int `json:"puntos"`
}
type Premio struct {
	ID     uint   `json:"id"`
	Nombre string `json:"nombre"`
	Puntos int    `json:"puntos_necesarios"`
}
type Catalogo struct {
	Recompensas []Premio `json:"recompensas"`
}
type Canje struct {
	ID           uint   `json:"id"`
	Estado       string `json:"estado"`
	RecompensaID uint   `json:"recompensa_id"`
	Puntos       int    `json:"puntos_utilizados"`
}

func deCanje(c fidelizacion.Canje) Canje {
	return Canje{c.ID, c.Estado, c.RecompensaID, c.PuntosUtilizados}
}

func actor(req *mcp.CallToolRequest) (fidelizacion.Quien, string) {
	if req.Extra == nil || req.Extra.TokenInfo == nil {
		return fidelizacion.Quien{}, ""
	}
	id, _ := req.Extra.TokenInfo.Extra["identidad"].(fidelizacion.Identidad)
	return fidelizacion.Quien{ClienteID: id.ClienteID, Administra: id.Rol == fidelizacion.RolAdministrador}, strconv.FormatUint(uint64(id.CuentaID), 10)
}
func registrar(nombre, usuario string, err error) error {
	resultado := "ok"
	codigo := ""
	switch {
	case err == nil:
	case errors.Is(err, fidelizacion.ErrProhibido):
		codigo = "403"
		resultado = "sin_permiso"
	case errors.Is(err, fidelizacion.ErrNoEncontrado):
		codigo = "404"
		resultado = "no_encontrado"
	case errors.Is(err, fidelizacion.ErrDatosInvalidos), errors.Is(err, fidelizacion.ErrEstadoInvalido), errors.Is(err, fidelizacion.ErrTransicionProhibida), errors.Is(err, fidelizacion.ErrPuntosInsuficientes), errors.Is(err, fidelizacion.ErrSucursalInactiva), errors.Is(err, fidelizacion.ErrClienteInactivo):
		codigo = "422"
		resultado = "regla_de_negocio"
	default:
		codigo = "500"
		resultado = "error_interno"
	}
	slog.Info("mcp", "herramienta", nombre, "usuario", usuario, "resultado", resultado)
	if err == nil {
		return nil
	}
	return errors.New(codigo + ": no se pudo completar la operación (" + resultado + ")")
}
func Nuevo(s Negocio) *mcp.Server {
	srv := mcp.NewServer(&mcp.Implementation{Name: "lealcafe", Version: "1.0.0"}, nil)
	mcp.AddTool(srv, &mcp.Tool{Name: "consultar_puntos", Description: "Consulta exclusivamente los puntos de la persona autenticada; no modifica su saldo."}, func(ctx context.Context, req *mcp.CallToolRequest, in Consulta) (*mcp.CallToolResult, Saldo, error) {
		q, u := actor(req)
		p, e := s.PuntosPara(q)
		return nil, Saldo{p.Saldo}, registrar("consultar_puntos", u, e)
	})
	mcp.AddTool(srv, &mcp.Tool{
		Name:        "listar_recompensas",
		Description: "Lista recompensas activas y los puntos necesarios del catálogo de LealCafé.",
		// El catálogo siempre devuelve un arreglo, también cuando está vacío.
		OutputSchema: map[string]any{
			"type":                 "object",
			"required":             []string{"recompensas"},
			"additionalProperties": false,
			"properties": map[string]any{
				"recompensas": map[string]any{
					"type": "array",
					"items": map[string]any{
						"type":                 "object",
						"required":             []string{"id", "nombre", "puntos_necesarios"},
						"additionalProperties": false,
						"properties": map[string]any{
							"id":                map[string]any{"type": "integer", "minimum": 0},
							"nombre":            map[string]any{"type": "string"},
							"puntos_necesarios": map[string]any{"type": "integer"},
						},
					},
				},
			},
		},
	}, func(ctx context.Context, req *mcp.CallToolRequest, in Consulta) (*mcp.CallToolResult, Catalogo, error) {
		_, u := actor(req)
		lista, e := s.ListarRecompensas()
		salida := Catalogo{Recompensas: []Premio{}}
		for _, r := range lista {
			if r.Activa {
				salida.Recompensas = append(salida.Recompensas, Premio{r.ID, r.Nombre, r.PuntosNecesarios})
			}
		}
		return nil, salida, registrar("listar_recompensas", u, e)
	})
	mcp.AddTool(srv, &mcp.Tool{Name: "ver_canje", Description: "Consulta un canje propio; administración puede ver cualquier canje."}, func(ctx context.Context, req *mcp.CallToolRequest, in ConID) (*mcp.CallToolResult, Canje, error) {
		q, u := actor(req)
		c, e := s.VerCanjePara(q, in.ID)
		return nil, deCanje(c), registrar("ver_canje", u, e)
	})
	mcp.AddTool(srv, &mcp.Tool{Name: "solicitar_canje", Description: "Solicita una recompensa a nombre del cliente autenticado. Queda solicitada hasta confirmación de administración. Requiere que el cliente lo pida expresamente."}, func(ctx context.Context, req *mcp.CallToolRequest, in NuevoCanje) (*mcp.CallToolResult, Canje, error) {
		q, u := actor(req)
		c, e := s.SolicitarCanjePor(q, fidelizacion.EntradaCanje{RecompensaID: in.RecompensaID, SucursalID: in.SucursalID})
		return nil, deCanje(c), registrar("solicitar_canje", u, e)
	})
	mcp.AddTool(srv, &mcp.Tool{Name: "cambiar_estado_canje", Description: "Confirma o cancela un canje solicitado. Exclusivo de administración. Conserva las reglas y notificaciones de la API."}, func(ctx context.Context, req *mcp.CallToolRequest, in Cambio) (*mcp.CallToolResult, Canje, error) {
		q, u := actor(req)
		c, e := s.CambiarEstadoCanjePor(q, in.ID, in.Estado)
		return nil, deCanje(c), registrar("cambiar_estado_canje", u, e)
	})
	return srv
}
func Manejador(srv *mcp.Server, tokens Tokens) http.Handler {
	verificar := func(_ context.Context, token string, _ *http.Request) (*auth.TokenInfo, error) {
		id, e := tokens.ValidarToken(token)
		if e != nil {
			return nil, auth.ErrInvalidToken
		}
		return &auth.TokenInfo{UserID: strconv.FormatUint(uint64(id.CuentaID), 10), Extra: map[string]any{"identidad": id}}, nil
	}
	guardia := auth.RequireBearerToken(verificar, &auth.RequireBearerTokenOptions{AllowMissingExpiration: true})
	transporte := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return srv }, &mcp.StreamableHTTPOptions{Stateless: true, DisableLocalhostProtection: true})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Extraer antes del guardia y quitar la consulta para los logs internos.
		r = r.Clone(r.Context())
		if r.Header.Get("Authorization") == "" && r.URL.Query().Get("token") != "" {
			r.Header.Set("Authorization", "Bearer "+r.URL.Query().Get("token"))
		}
		q := r.URL.Query()
		q.Del("token")
		r.URL.RawQuery = q.Encode()
		r.RequestURI = r.URL.RequestURI()
		guardia(transporte).ServeHTTP(w, r)
	})
}
