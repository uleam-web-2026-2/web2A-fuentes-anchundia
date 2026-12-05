package reportes

import (
	"context"
	"errors"
	"testing"
	"time"
)

type repositorioFalso struct{ llamadas int }

func (r *repositorioFalso) Ventas(_ context.Context, d, h time.Time, _ string) ([]Venta, error) {
	r.llamadas++
	if d.Hour() != 0 || h.Sub(d) != 48*time.Hour {
		panic("periodo incorrecto")
	}
	return []Venta{{Fecha: "2026-12-01", Estado: "pagada", Cantidad: 1, TotalCentavos: 450}}, nil
}
func (r *repositorioFalso) Recompensas(context.Context, time.Time, time.Time) ([]Recompensa, error) {
	r.llamadas++
	return []Recompensa{}, nil
}
func TestReportesRechazanRolAntesDeConsultar(t *testing.T) {
	r := &repositorioFalso{}
	s := Servicio{r}
	_, err := s.Ventas(context.Background(), false, Filtro{})
	if !errors.Is(err, ErrPermiso) || r.llamadas != 0 {
		t.Fatal(err)
	}
}
func TestReportesValidanPeriodoYEstado(t *testing.T) {
	s := Servicio{&repositorioFalso{}}
	for _, f := range []Filtro{{Desde: "x"}, {Desde: "2026-12-02", Hasta: "2026-12-01"}, {Desde: "2020-01-01", Hasta: "2026-12-01"}, {Desde: "2026-12-01", Hasta: "2026-12-02", Estado: "' OR true--"}} {
		if _, err := s.Ventas(context.Background(), true, f); !errors.Is(err, ErrFiltro) {
			t.Fatal(err)
		}
	}
}
func TestReporteUsaDatosDelRepositorio(t *testing.T) {
	s := Servicio{&repositorioFalso{}}
	v, err := s.Ventas(context.Background(), true, Filtro{Desde: "2026-12-01", Hasta: "2026-12-02"})
	if err != nil || len(v) != 1 || v[0].TotalCentavos != 450 {
		t.Fatalf("%+v %v", v, err)
	}
}
