package main

import (
	"errors"
	"regexp"
	"time"
)

const (
	tipoSolicitado   = "pago_solicitado"
	tipoAprobado     = "pago_aprobado"
	tipoRechazado    = "pago_rechazado"
	monedaUSD        = "USD"
	prefijoResultado = "resultado-"
)

var (
	errSolicitudInvalida = errors.New("solicitud de pago inválida")
	formatoID            = regexp.MustCompile("^[A-Za-z0-9_-]{1,64}$")
)

type solicitud struct {
	Version       int       `json:"version"`
	EventoID      string    `json:"event_id"`
	Tipo          string    `json:"tipo"`
	PagoID        string    `json:"pago_id"`
	MontoCentavos int64     `json:"monto_centavos"`
	Moneda        string    `json:"moneda"`
	Cupon         string    `json:"cupon"`
	MedioPrueba   string    `json:"medio_prueba"`
	OcurridoEn    time.Time `json:"ocurrido_en"`
}

type resultado struct {
	Version       int       `json:"version"`
	EventoID      string    `json:"event_id"`
	Tipo          string    `json:"tipo"`
	PagoID        string    `json:"pago_id"`
	MontoCentavos int64     `json:"monto_centavos"`
	Moneda        string    `json:"moneda"`
	OcurridoEn    time.Time `json:"ocurrido_en"`
	MotivoCodigo  string    `json:"motivo_codigo,omitempty"`
}

func simularCobro(s solicitud, ahora time.Time) (resultado, error) {
	if s.Version != 1 || s.Tipo != tipoSolicitado || !formatoID.MatchString(s.EventoID) ||
		!formatoID.MatchString(s.PagoID) || len(prefijoResultado+s.PagoID) > 64 ||
		s.MontoCentavos <= 0 || s.Moneda != monedaUSD || s.OcurridoEn.IsZero() ||
		(s.MedioPrueba != "aprobacion" && s.MedioPrueba != "rechazo") {
		return resultado{}, errSolicitudInvalida
	}

	res := resultado{
		Version: 1, EventoID: prefijoResultado + s.PagoID, Tipo: tipoRechazado,
		PagoID: s.PagoID, Moneda: monedaUSD, OcurridoEn: ahora.UTC().Truncate(time.Microsecond),
	}
	if s.Cupon != "" && s.Cupon != "BIENVENIDA10" {
		res.MotivoCodigo = "cupon_invalido"
		return res, nil
	}
	if s.MedioPrueba == "rechazo" {
		res.MotivoCodigo = "tarjeta_rechazada"
		return res, nil
	}
	res.Tipo = tipoAprobado
	res.MontoCentavos = s.MontoCentavos
	if s.Cupon != "" {
		res.MontoCentavos -= s.MontoCentavos / 10
	}
	return res, nil
}
