package herramientas

import (
	"context"
	"encoding/json"
	"slices"
	"testing"
	"time"

	"fidelizacion/internal/fidelizacion"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type negocioCatalogo struct {
	Negocio
	recompensas []fidelizacion.Recompensa
}

func (n negocioCatalogo) ListarRecompensas() ([]fidelizacion.Recompensa, error) {
	return n.recompensas, nil
}

func TestCatalogoMCPDevuelveUnArreglo(t *testing.T) {
	for _, entrada := range []struct {
		nombre      string
		recompensas []fidelizacion.Recompensa
		esperadas   []Premio
	}{
		{nombre: "catálogo vacío"},
		{
			nombre: "solo recompensas activas",
			recompensas: []fidelizacion.Recompensa{
				{ID: 1, Nombre: "Café", PuntosNecesarios: 40, Activa: true},
				{ID: 2, Nombre: "Té", PuntosNecesarios: 30},
			},
			esperadas: []Premio{{ID: 1, Nombre: "Café", Puntos: 40}},
		},
	} {
		t.Run(entrada.nombre, func(t *testing.T) {
			ctx, cancelar := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancelar()
			cliente, servidor := mcp.NewInMemoryTransports()
			sesionServidor, err := Nuevo(negocioCatalogo{recompensas: entrada.recompensas}).Connect(ctx, servidor, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer sesionServidor.Close()
			sesionCliente, err := mcp.NewClient(&mcp.Implementation{Name: "prueba-catalogo", Version: "1"}, nil).Connect(ctx, cliente, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer sesionCliente.Close()

			lista, err := sesionCliente.ListTools(ctx, nil)
			if err != nil {
				t.Fatal(err)
			}
			indice := slices.IndexFunc(lista.Tools, func(herramienta *mcp.Tool) bool {
				return herramienta.Name == "listar_recompensas"
			})
			if indice < 0 {
				t.Fatal("falta la herramienta listar_recompensas")
			}
			raw, err := json.Marshal(lista.Tools[indice].OutputSchema)
			if err != nil {
				t.Fatal(err)
			}
			var esquema struct {
				Properties map[string]struct {
					Type string `json:"type"`
				} `json:"properties"`
			}
			if err = json.Unmarshal(raw, &esquema); err != nil {
				t.Fatal(err)
			}
			if esquema.Properties["recompensas"].Type != "array" {
				t.Fatalf("el esquema debe describir un arreglo: %s", raw)
			}

			resultado, err := sesionCliente.CallTool(ctx, &mcp.CallToolParams{Name: "listar_recompensas", Arguments: map[string]any{}})
			if err != nil {
				t.Fatal(err)
			}
			if resultado.IsError {
				t.Fatalf("error de la herramienta: %s", texto(resultado))
			}
			raw, err = json.Marshal(resultado.StructuredContent)
			if err != nil {
				t.Fatal(err)
			}
			var salida Catalogo
			if err = json.Unmarshal(raw, &salida); err != nil {
				t.Fatal(err)
			}
			if salida.Recompensas == nil || !slices.Equal(salida.Recompensas, entrada.esperadas) {
				t.Fatalf("respuesta inesperada: %s", raw)
			}
		})
	}
}
