package transporte

import (
	"context"
	"fidelizacion/internal/asistente"
	"fidelizacion/internal/fidelizacion"
	"github.com/gin-gonic/gin"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type modeloFijo struct{ tarda time.Duration }

func (m modeloFijo) Completar(ctx context.Context, _, _ string) (string, error) {
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case <-time.After(m.tarda):
		return `{"entendido":true,"recompensa_id":1}`, nil
	}
}

type negocioFalso struct{}

func (negocioFalso) PuntosPara(fidelizacion.Quien) (fidelizacion.ConsultaPuntos, error) {
	return fidelizacion.ConsultaPuntos{Saldo: 50}, nil
}
func (negocioFalso) ListarRecompensas() ([]fidelizacion.Recompensa, error) {
	return []fidelizacion.Recompensa{{ID: 1, Nombre: "Café", PuntosNecesarios: 40, Activa: true}}, nil
}
func peticion(a *Asistente, id uint) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Set("cuenta_id", id)
	c.Set("cliente_id", id)
	c.Request = httptest.NewRequest("POST", "/recompensas/recomendar", strings.NewReader(`{"texto":"quiero café"}`))
	a.recomendar(c)
	return w
}
func TestPasadoElLimiteDeLaIA429PorUsuario(t *testing.T) {
	gin.SetMode(gin.TestMode)
	a := &Asistente{Ayudante: asistente.Nuevo(modeloFijo{}, time.Second), Negocio: negocioFalso{}, Limite: 3}
	for i := 0; i < 3; i++ {
		if w := peticion(a, 1); w.Code != 200 {
			t.Fatalf("%d %s", w.Code, w.Body)
		}
	}
	if w := peticion(a, 1); w.Code != 429 {
		t.Fatal(w.Code)
	}
	if w := peticion(a, 2); w.Code != 200 {
		t.Fatal(w.Code)
	}
}
func TestConElModeloLentoRespondeATiempoConUnMensaje(t *testing.T) {
	a := &Asistente{Ayudante: asistente.Nuevo(modeloFijo{time.Minute}, 100*time.Millisecond), Negocio: negocioFalso{}, Limite: 10}
	inicio := time.Now()
	w := peticion(a, 1)
	if w.Code != 503 || time.Since(inicio) > time.Second || !strings.Contains(w.Body.String(), "catálogo") {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
}
func TestConfiguracionLimitaIAAVeinte(t *testing.T) {
	for _, valor := range []string{"0", "21", "x"} {
		if _, e := LimiteIA(func(string) string { return valor }); e == nil {
			t.Fatal(valor)
		}
	}
}
