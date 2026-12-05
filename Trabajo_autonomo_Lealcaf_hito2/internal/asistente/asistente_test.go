package asistente

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

type modeloFalso struct {
	respuesta     string
	tarda         time.Duration
	err           error
	instrucciones string
}

func (m *modeloFalso) Completar(ctx context.Context, i, _ string) (string, error) {
	m.instrucciones = i
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case <-time.After(m.tarda):
		return m.respuesta, m.err
	}
}
func catalogo() []Recompensa {
	return []Recompensa{{ID: 1, Nombre: "Café", Puntos: 40}, {ID: 2, Nombre: "Pastel", Puntos: 70}}
}

func TestInterpretarUnaFraseBuena(t *testing.T) {
	m := &modeloFalso{respuesta: `{"entendido":true,"recompensa_id":1}`}
	s, err := Nuevo(m, time.Second).Recomendar(context.Background(), "Quiero café", 50, catalogo())
	if err != nil || s.RecomendadaID != 1 || len(s.Opciones) != 2 || !s.Opciones[0].PuedeCanjear || s.Opciones[1].PuntosFaltantes != 20 {
		t.Fatalf("sugerencia=%+v error=%v", s, err)
	}
}
func TestLoQueInventaElModeloNoPasa(t *testing.T) {
	for _, respuesta := range []string{`no es JSON`, `{"entendido":false}`, `{"entendido":true,"recompensa_id":999}`, `{"entendido":true,"recompensa_id":-1}`} {
		_, err := Nuevo(&modeloFalso{respuesta: respuesta}, time.Second).Recomendar(context.Background(), "café", 50, catalogo())
		if !errors.Is(err, ErrNoEntendio) {
			t.Fatalf("respuesta %s: %v", respuesta, err)
		}
	}
}
func TestSiElModeloTardaSeCortaATiempo(t *testing.T) {
	inicio := time.Now()
	_, err := Nuevo(&modeloFalso{tarda: 30 * time.Second}, 100*time.Millisecond).Recomendar(context.Background(), "café", 50, catalogo())
	if !errors.Is(err, ErrNoDisponible) || time.Since(inicio) > time.Second {
		t.Fatalf("%v tras %v", err, time.Since(inicio))
	}
}
func TestSiElModeloFallaNoEstaDisponible(t *testing.T) {
	_, err := Nuevo(&modeloFalso{err: errors.New("fallo del proveedor")}, time.Second).Recomendar(context.Background(), "café", 50, catalogo())
	if !errors.Is(err, ErrNoDisponible) {
		t.Fatal(err)
	}
}
func TestAlModeloSoloVanPuntosYCatalogo(t *testing.T) {
	m := &modeloFalso{respuesta: `{"entendido":true,"recompensa_id":2}`}
	_, err := Nuevo(m, time.Second).Recomendar(context.Background(), "pastel", 10, catalogo())
	if err != nil || !strings.Contains(m.instrucciones, `"saldo":10`) || !strings.Contains(m.instrucciones, "Pastel") {
		t.Fatal("falta contexto del negocio")
	}
	for _, prohibido := range []string{"correo", "cedula", "cliente_id", "password"} {
		if strings.Contains(m.instrucciones, prohibido) {
			t.Fatalf("dato innecesario %s", prohibido)
		}
	}
}
func TestFraseInvalidaYCatalogoVacio(t *testing.T) {
	for _, frase := range []string{"", strings.Repeat("á", 301)} {
		if _, err := Nuevo(nil, time.Second).Recomendar(context.Background(), frase, 0, nil); !errors.Is(err, ErrFraseInvalida) {
			t.Fatal(err)
		}
	}
	s, err := Nuevo(nil, time.Second).Recomendar(context.Background(), "café", 0, nil)
	if err != nil || len(s.Opciones) != 0 {
		t.Fatal("el catálogo vacío debe resolverse sin proveedor")
	}
}
