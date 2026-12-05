package transporte

import (
	"context"
	"fidelizacion/internal/reportes"
	"github.com/gin-gonic/gin"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type reportesFalsos struct{}

func (reportesFalsos) Ventas(context.Context, time.Time, time.Time, string) ([]reportes.Venta, error) {
	return []reportes.Venta{{Fecha: "2026-12-01", Estado: "pagada", Cantidad: 1, TotalCentavos: 450}}, nil
}
func (reportesFalsos) Recompensas(context.Context, time.Time, time.Time) ([]reportes.Recompensa, error) {
	return []reportes.Recompensa{{ID: "1", Nombre: "Café", Cantidad: 2}}, nil
}
func TestGraphQLDosReportesConDatos(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h, e := NuevoGraphQL(reportes.Servicio{Repo: reportesFalsos{}})
	if e != nil {
		t.Fatal(e)
	}
	r := gin.New()
	r.POST("/graphql", func(c *gin.Context) { c.Set("rol", "administrador"); c.Next() }, h)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("POST", "/graphql", strings.NewReader(`{"query":"{ ventas(desde:\"2026-12-01\",hasta:\"2026-12-02\") { fecha cantidad totalCentavos } recompensasMasCanjeadas(desde:\"2026-12-01\",hasta:\"2026-12-02\") { nombre cantidad } }"}`)))
	if w.Code != 200 || strings.Contains(w.Body.String(), `"errors"`) || !strings.Contains(w.Body.String(), "450") {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
}
func TestGraphQLRechazaComplejidadFragmentosYCiclos(t *testing.T) {
	for _, q := range []string{"{ " + strings.Repeat("a:ventas(desde:\"2026-12-01\",hasta:\"2026-12-01\"){cantidad} ", 201) + "}", "query { ...A } fragment A on Query { ...A }", "{ a { b { c { d { e { f { g { h { i } } } } } } } } }"} {
		if validarConsulta(q) == nil {
			t.Fatal("aceptó consulta excesiva o cíclica")
		}
	}
}
