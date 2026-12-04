package fidelizacion

import (
	"context"
	"errors"
	"log/slog"
	"time"
)

const (
	EstadoPagoPagado    = "pagada"
	EstadoPagoRechazado = "rechazada"
	tipoPagoAprobado    = "pago_aprobado"
	tipoPagoRechazado   = "pago_rechazado"
)

var errResultadoPagoInvalido = errors.New("resultado de pago inválido")

// ResultadoPago es la respuesta del microservicio en la cola compartida.
type ResultadoPago struct {
	Version       int       `json:"version"`
	EventoID      string    `json:"event_id"`
	Tipo          string    `json:"tipo"`
	PagoID        string    `json:"pago_id"`
	MontoCentavos int       `json:"monto_centavos"`
	Moneda        string    `json:"moneda"`
	OcurridoEn    time.Time `json:"ocurrido_en"`
	MotivoCodigo  string    `json:"motivo_codigo,omitempty"`
}

func (resultado ResultadoPago) validar() error {
	if resultado.Version != 1 || !identificadorPago.MatchString(resultado.PagoID) ||
		resultado.EventoID != "resultado-"+resultado.PagoID || resultado.Moneda != monedaPago ||
		resultado.OcurridoEn.IsZero() {
		return errResultadoPagoInvalido
	}
	switch resultado.Tipo {
	case tipoPagoAprobado:
		if resultado.MontoCentavos > 0 && resultado.MotivoCodigo == "" {
			return nil
		}
	case tipoPagoRechazado:
		if resultado.MontoCentavos == 0 &&
			(resultado.MotivoCodigo == "cupon_invalido" || resultado.MotivoCodigo == "tarjeta_rechazada") {
			return nil
		}
	}
	return errResultadoPagoInvalido
}

// ProcesarResultadoPago aplica un resultado y emite el aviso solo tras el commit.
func (s *Servicio) ProcesarResultadoPago(ctx context.Context) (bool, error) {
	var destinatario uint
	var aviso Aviso
	procesado, err := s.Repo.ConsumirResultadoPago(ctx, func(tx TransaccionResultadoPago, resultado ResultadoPago) error {
		if err := resultado.validar(); err != nil {
			return err
		}
		solicitud, err := tx.BloquearSolicitudPago(resultado.PagoID)
		if err != nil {
			return err
		}
		if solicitud.Estado != EstadoPagoPendiente {
			// Una entrega repetida no acredita puntos ni repite el aviso.
			return nil
		}
		if resultado.Tipo == tipoPagoAprobado {
			if resultado.MontoCentavos > solicitud.MontoCentavos {
				return errResultadoPagoInvalido
			}
			if err := materializarCompraPagada(tx, &solicitud, resultado); err != nil {
				return err
			}
		} else {
			solicitud.Estado = EstadoPagoRechazado
			solicitud.MotivoCodigo = resultado.MotivoCodigo
		}
		if err := tx.GuardarResultadoPago(solicitud); err != nil {
			return err
		}
		destinatario = solicitud.ClienteID
		aviso = Aviso{Tipo: resultado.Tipo, PagoID: solicitud.PagoID, Estado: solicitud.Estado}
		if solicitud.CompraID != nil {
			aviso.ID = *solicitud.CompraID
		}
		return nil
	})
	if err != nil {
		return false, err
	}
	if destinatario != 0 && s.avisos != nil {
		s.avisos.Enviar(destinatario, aviso)
	}
	return procesado, nil
}

func materializarCompraPagada(tx TransaccionResultadoPago, solicitud *SolicitudPago, resultado ResultadoPago) error {
	// Usa el mismo bloqueo que el registro de compras y la confirmación de canjes.
	if _, err := tx.Cliente(solicitud.ClienteID, true); err != nil {
		return err
	}
	fecha := resultado.OcurridoEn.UTC()
	compra := Compra{
		ClienteID:     solicitud.ClienteID,
		SucursalID:    solicitud.SucursalID,
		Fecha:         fecha,
		Total:         float64(resultado.MontoCentavos) / 100,
		NumeroFactura: "PAGO-" + solicitud.PagoID,
	}
	if err := tx.CrearCompra(&compra); err != nil {
		return err
	}
	puntos := (resultado.MontoCentavos / 100) * PuntosPorDolar
	if puntos > 0 {
		vence := fecha.AddDate(0, MesesVigencia, 0)
		movimiento := MovimientoPuntos{
			ClienteID: solicitud.ClienteID, CompraID: &compra.ID, Tipo: TipoAcumulacion,
			Puntos: puntos, Fecha: fecha, FechaVencimiento: &vence,
		}
		if err := tx.CrearMovimiento(&movimiento); err != nil {
			return err
		}
	}
	solicitud.Estado = EstadoPagoPagado
	solicitud.MontoPagadoCentavos = &resultado.MontoCentavos
	solicitud.CompraID = &compra.ID
	return nil
}

// EscucharResultadosPago espera trabajo en la cola hasta cancelar el contexto.
func (s *Servicio) EscucharResultadosPago(ctx context.Context) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for ctx.Err() == nil {
		procesado, err := s.ProcesarResultadoPago(ctx)
		if err != nil && ctx.Err() == nil {
			slog.Warn("no se pudo aplicar el resultado de pago; seguirá pendiente", "componente", "pagos")
		}
		if procesado && err == nil {
			continue
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
