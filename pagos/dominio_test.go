package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func solicitudEjemplo() solicitud {
	return solicitud{
		Version: 1, EventoID: "E-1", Tipo: tipoSolicitado, PagoID: "P-1",
		MontoCentavos: 500, Moneda: monedaUSD, MedioPrueba: "aprobacion",
		OcurridoEn: time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC),
	}
}

func TestSimularCobro(t *testing.T) {
	casos := []struct {
		nombre, cupon, tarjeta, tipo, motivo string
		total                                int64
	}{
		{"aprobación sin cupón", "", "aprobacion", tipoAprobado, "", 500},
		{"cupón de diez por ciento", "BIENVENIDA10", "aprobacion", tipoAprobado, "", 450},
		{"cupón desconocido", "DESCONOCIDO", "aprobacion", tipoRechazado, "cupon_invalido", 0},
		{"tarjeta simulada rechazada", "", "rechazo", tipoRechazado, "tarjeta_rechazada", 0},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			entrada := solicitudEjemplo()
			entrada.Cupon, entrada.MedioPrueba = caso.cupon, caso.tarjeta
			momento := entrada.OcurridoEn.Add(time.Second)
			got, err := simularCobro(entrada, momento)
			if err != nil {
				t.Fatal(err)
			}
			if got.Tipo != caso.tipo || got.MontoCentavos != caso.total || got.MotivoCodigo != caso.motivo ||
				got.EventoID != "resultado-P-1" || got.PagoID != entrada.PagoID ||
				got.Version != entrada.Version || !got.OcurridoEn.Equal(momento) || got.Moneda != monedaUSD {
				t.Fatalf("resultado inesperado: %+v", got)
			}
		})
	}
}

func TestSimularCobroRechazaMensajeFueraDelContrato(t *testing.T) {
	entrada := solicitudEjemplo()
	entrada.MedioPrueba = "valor-no-permitido"
	if _, err := simularCobro(entrada, time.Now()); !errors.Is(err, errSolicitudInvalida) {
		t.Fatalf("esperaba error de contrato, obtuvo %v", err)
	}
}

type baseSaludFalsa struct{ falla bool }

func (b baseSaludFalsa) Ping(_ context.Context) error {
	if b.falla {
		return errors.New("error interno de la base")
	}
	return nil
}

func TestSaludDistingueDependencias(t *testing.T) {
	casos := []struct {
		nombre      string
		pagos, cola baseSaludFalsa
		codigo      int
	}{
		{"disponible", baseSaludFalsa{}, baseSaludFalsa{}, http.StatusOK},
		{"base de cobros caída", baseSaludFalsa{falla: true}, baseSaludFalsa{}, http.StatusServiceUnavailable},
		{"cola caída", baseSaludFalsa{}, baseSaludFalsa{falla: true}, http.StatusServiceUnavailable},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			w := httptest.NewRecorder()
			servidor(caso.pagos, caso.cola).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/salud", nil))
			if w.Code != caso.codigo {
				t.Fatalf("esperaba %d, recibió %d", caso.codigo, w.Code)
			}
			if strings.Contains(w.Body.String(), "error interno") {
				t.Fatal("la respuesta pública revela detalles de la base")
			}
		})
	}
}
