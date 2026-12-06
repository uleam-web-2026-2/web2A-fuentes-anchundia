// Package reportes contiene las consultas de negocio del criterio 2.4.
package reportes

import (
	"context"
	"errors"
	"time"
)

var ErrFiltro = errors.New("indica fechas YYYY-MM-DD, hasta 366 días, y un estado válido")
var ErrPermiso = errors.New("solo administración puede consultar reportes")

type Filtro struct{ Desde, Hasta, Estado string }
type Venta struct {
	Fecha         string          `json:"fecha"`
	Estado        string          `json:"estado"`
	Cantidad      int             `json:"cantidad"`
	TotalCentavos int64           `json:"totalCentavos"`
	PorMedio      []VentaPorMedio `json:"porMedio"`
}
type VentaPorMedio struct {
	Metodo        string `json:"metodo"`
	Cantidad      int    `json:"cantidad"`
	TotalCentavos int64  `json:"totalCentavos"`
}
type Recompensa struct {
	ID       string `json:"id"`
	Nombre   string `json:"nombre"`
	Cantidad int    `json:"cantidad"`
}
type Repositorio interface {
	Ventas(context.Context, time.Time, time.Time, string) ([]Venta, error)
	Recompensas(context.Context, time.Time, time.Time) ([]Recompensa, error)
}
type Servicio struct{ Repo Repositorio }

func periodo(f Filtro) (time.Time, time.Time, error) {
	zona := time.FixedZone("Ecuador", -5*60*60)
	d, err := time.ParseInLocation("2006-01-02", f.Desde, zona)
	if err != nil {
		return time.Time{}, time.Time{}, ErrFiltro
	}
	h, err := time.ParseInLocation("2006-01-02", f.Hasta, zona)
	if err != nil || h.Before(d) || h.Sub(d) > 365*24*time.Hour {
		return time.Time{}, time.Time{}, ErrFiltro
	}
	return d, h.AddDate(0, 0, 1), nil
}
func (s Servicio) Ventas(ctx context.Context, administra bool, f Filtro) ([]Venta, error) {
	if !administra {
		return nil, ErrPermiso
	}
	switch f.Estado {
	case "", "pagada", "pendiente", "rechazada", "vencida", "anulada":
	default:
		return nil, ErrFiltro
	}
	d, h, err := periodo(f)
	if err != nil {
		return nil, err
	}
	return s.Repo.Ventas(ctx, d, h, f.Estado)
}
func (s Servicio) Recompensas(ctx context.Context, administra bool, f Filtro) ([]Recompensa, error) {
	if !administra {
		return nil, ErrPermiso
	}
	d, h, err := periodo(f)
	if err != nil {
		return nil, err
	}
	return s.Repo.Recompensas(ctx, d, h)
}
