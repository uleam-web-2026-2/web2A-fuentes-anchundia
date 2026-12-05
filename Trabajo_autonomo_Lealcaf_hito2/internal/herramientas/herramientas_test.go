package herramientas

import (
	"context"
	"encoding/json"
	"fidelizacion/internal/fidelizacion"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type repoMemoria struct {
	fidelizacion.Repositorio
	canje  fidelizacion.Canje
	avisos int
}

func (r *repoMemoria) Cliente(id uint, _ bool) (fidelizacion.Cliente, error) {
	return fidelizacion.Cliente{ID: id, Activo: true}, nil
}
func (r *repoMemoria) Saldo(id uint) (int, error)                                { return int(id) * 50, nil }
func (r *repoMemoria) Movimientos(uint) ([]fidelizacion.MovimientoPuntos, error) { return nil, nil }
func (r *repoMemoria) Canje(id uint, _ bool) (fidelizacion.Canje, error) {
	if id != r.canje.ID {
		return fidelizacion.Canje{}, fidelizacion.ErrNoEncontrado
	}
	return r.canje, nil
}
func (r *repoMemoria) RecompensasActivas() ([]fidelizacion.Recompensa, error) {
	return []fidelizacion.Recompensa{{ID: 1, Nombre: "Café", PuntosNecesarios: 40, Activa: true}}, nil
}
func (r *repoMemoria) EnTransaccion(f func(fidelizacion.RepositorioTransaccion) error) error {
	return f(r)
}
func (r *repoMemoria) CambiarEstadoCanje(id uint, desde, hasta string) error {
	if r.canje.ID != id || r.canje.Estado != desde {
		return fidelizacion.ErrTransicionProhibida
	}
	r.canje.Estado = hasta
	return nil
}
func (r *repoMemoria) CrearMovimiento(*fidelizacion.MovimientoPuntos) error { return nil }
func (r *repoMemoria) Enviar(_ uint, _ fidelizacion.Aviso)                  { r.avisos++ }

type tokensFalsos struct{}

func (tokensFalsos) ValidarToken(s string) (fidelizacion.Identidad, error) {
	switch s {
	case "ana":
		return fidelizacion.Identidad{CuentaID: 1, ClienteID: 1, Rol: fidelizacion.RolCliente}, nil
	case "eva":
		return fidelizacion.Identidad{CuentaID: 2, ClienteID: 2, Rol: fidelizacion.RolCliente}, nil
	case "admin":
		return fidelizacion.Identidad{CuentaID: 3, Rol: fidelizacion.RolAdministrador}, nil
	}
	return fidelizacion.Identidad{}, fidelizacion.ErrTokenInvalido
}

type bearer string

func (b bearer) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("Authorization", "Bearer "+string(b))
	return http.DefaultTransport.RoundTrip(r)
}
func entorno(t *testing.T) (string, *repoMemoria) {
	t.Helper()
	r := &repoMemoria{canje: fidelizacion.Canje{ID: 7, ClienteID: 1, Estado: fidelizacion.EstadoSolicitado, PuntosUtilizados: 40}}
	s := &fidelizacion.Servicio{Repo: r}
	s.AvisarCon(r)
	h := httptest.NewServer(Manejador(Nuevo(s), tokensFalsos{}))
	t.Cleanup(h.Close)
	return h.URL + "/mcp", r
}
func conectar(t *testing.T, url, tk string, cabecera bool) (*mcp.ClientSession, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	trans := &mcp.StreamableClientTransport{Endpoint: url, MaxRetries: -1}
	if cabecera {
		trans.HTTPClient = &http.Client{Transport: bearer(tk)}
	} else if tk != "" {
		trans.Endpoint += "?token=" + tk
	}
	s, e := mcp.NewClient(&mcp.Implementation{Name: "auditoria", Version: "1"}, nil).Connect(ctx, trans, nil)
	if e == nil {
		t.Cleanup(func() { s.Close() })
	}
	return s, e
}
func llamar(t *testing.T, s *mcp.ClientSession, nombre string, args map[string]any) *mcp.CallToolResult {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	r, e := s.CallTool(ctx, &mcp.CallToolParams{Name: nombre, Arguments: args})
	if e != nil {
		t.Fatal(e)
	}
	return r
}
func texto(r *mcp.CallToolResult) string {
	var b strings.Builder
	for _, v := range r.Content {
		if c, ok := v.(*mcp.TextContent); ok {
			b.WriteString(c.Text)
		}
	}
	return b.String()
}
func TestListaLasHerramientasConDescripcionYParametros(t *testing.T) {
	url, _ := entorno(t)
	s, e := conectar(t, url, "ana", true)
	if e != nil {
		t.Fatal(e)
	}
	lista, e := s.ListTools(context.Background(), nil)
	if e != nil || len(lista.Tools) < 3 {
		t.Fatalf("lista=%+v error=%v", lista, e)
	}
	for _, h := range lista.Tools {
		b, _ := json.Marshal(h.InputSchema)
		if h.Description == "" || !strings.Contains(string(b), "properties") {
			t.Fatal(h.Name)
		}
	}
}
func TestCadaQuienVeSoloLoSuyo(t *testing.T) {
	url, _ := entorno(t)
	for _, cabecera := range []bool{true, false} {
		s, e := conectar(t, url, "eva", cabecera)
		if e != nil {
			t.Fatal(e)
		}
		r := llamar(t, s, "consultar_puntos", map[string]any{})
		if r.IsError || !strings.Contains(texto(r), "100") {
			t.Fatal(texto(r))
		}
		r = llamar(t, s, "ver_canje", map[string]any{"id": 7})
		if !r.IsError || !strings.HasPrefix(texto(r), "403") {
			t.Fatal("eva vio el canje de ana")
		}
	}
}
func TestSinTokenSeRechaza(t *testing.T) {
	url, _ := entorno(t)
	for _, tk := range []string{"", "falso"} {
		if _, e := conectar(t, url, tk, false); e == nil {
			t.Fatal("aceptó una sesión inválida")
		}
	}
}
func TestLaIANoPuedeMasQueLaPersona(t *testing.T) {
	url, repo := entorno(t)
	ana, e := conectar(t, url, "ana", true)
	if e != nil {
		t.Fatal(e)
	}
	r := llamar(t, ana, "cambiar_estado_canje", map[string]any{"id": 7, "estado": "confirmado"})
	if !r.IsError || !strings.HasPrefix(texto(r), "403") || repo.canje.Estado != "solicitado" || repo.avisos != 0 {
		t.Fatal("modificó sin permiso")
	}
	admin, e := conectar(t, url, "admin", false)
	if e != nil {
		t.Fatal(e)
	}
	r = llamar(t, admin, "cambiar_estado_canje", map[string]any{"id": 7, "estado": "confirmado"})
	if r.IsError || repo.avisos != 1 {
		t.Fatalf("%s avisos=%d", texto(r), repo.avisos)
	}
	r = llamar(t, admin, "cambiar_estado_canje", map[string]any{"id": 7, "estado": "cancelado"})
	if !r.IsError || !strings.HasPrefix(texto(r), "422") || repo.avisos != 1 {
		t.Fatal("no respetó la máquina de estados")
	}
}
