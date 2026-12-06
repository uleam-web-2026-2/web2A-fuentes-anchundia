package fidelizacion

import (
	"context"
	"strings"
	"time"
)

const (
	MetodoTarjeta     = "tarjeta"
	MetodoEfectivo    = "efectivo"
	MetodoDeUna       = "deuna"
	EstadoPagoVencido = "vencida"
	EstadoPagoAnulado = "anulada"
)

func (p SolicitudPago) VenceEn() *time.Time {
	var vigencia time.Duration
	switch p.Metodo {
	case MetodoEfectivo:
		vigencia = 2 * time.Hour
	case MetodoDeUna:
		vigencia = 24 * time.Hour
	default:
		return nil
	}
	vence := p.Fecha.Add(vigencia)
	return &vence
}

func (p SolicitudPago) Referencia() string {
	if p.Metodo == MetodoDeUna {
		return "DEUNA-" + p.PagoID
	}
	return ""
}

func (p SolicitudPago) estadoEn(instante time.Time) string {
	if vence := p.VenceEn(); p.Estado == EstadoPagoPendiente && vence != nil && !instante.Before(*vence) {
		return EstadoPagoVencido
	}
	return p.Estado
}

func (p SolicitudPago) EstadoPedido() string {
	if p.estadoPedidoActual != "" {
		return p.estadoPedidoActual
	}
	switch p.Estado {
	case EstadoPagoPagado:
		return "pagado"
	case EstadoPagoAnulado:
		return "cancelado"
	default:
		return "pendiente"
	}
}

func (s *Servicio) SolicitarPagoManual(ctx context.Context, q Quien, entrada EntradaSolicitudPago, metodo string) (SolicitudPago, error) {
	if q.Administra || q.ClienteID == 0 {
		return SolicitudPago{}, ErrProhibido
	}
	if metodo != MetodoEfectivo && metodo != MetodoDeUna {
		return SolicitudPago{}, ErrDatosInvalidos
	}
	if entrada.Cupon != "" {
		return SolicitudPago{}, errorConMensaje(ErrDatosInvalidos, "el cupón se aplica en el pago con tarjeta")
	}
	p, err := s.prepararSolicitudPago(q.ClienteID, entrada, metodo)
	if err != nil {
		return SolicitudPago{}, err
	}
	return s.Repo.GuardarPagoManual(ctx, p)
}

func (s *Servicio) ConfirmarEfectivo(ctx context.Context, q Quien, id string) (SolicitudPago, error) {
	return s.confirmarPagoManual(ctx, q, id, MetodoEfectivo, "")
}

func (s *Servicio) ConfirmarDeUna(ctx context.Context, q Quien, id, comprobante string) (SolicitudPago, error) {
	return s.confirmarPagoManual(ctx, q, id, MetodoDeUna, strings.TrimSpace(comprobante))
}

func (s *Servicio) confirmarPagoManual(ctx context.Context, q Quien, id, metodo, comprobante string) (SolicitudPago, error) {
	if !q.Administra {
		return SolicitudPago{}, ErrProhibido
	}
	if !identificadorPago.MatchString(id) {
		return SolicitudPago{}, ErrDatosInvalidos
	}
	var pago SolicitudPago
	err := s.Repo.EnTransaccionPago(ctx, func(tx TransaccionResultadoPago) error {
		var err error
		pago, err = tx.BloquearSolicitudPago(id)
		if err != nil {
			return err
		}
		instante := ahora().UTC()
		if pago.estadoEn(instante) != EstadoPagoPendiente {
			return errorConMensaje(ErrSolicitudPagoEnConflicto, "el pago ya no está por confirmar")
		}
		if pago.Metodo != metodo {
			return errorConMensaje(ErrSolicitudPagoEnConflicto, "el método no corresponde a este pago")
		}
		if metodo == MetodoDeUna && !identificadorPago.MatchString(comprobante) {
			return errorConMensaje(ErrDatosInvalidos, "indica un número de comprobante válido")
		}
		pago.Comprobante = comprobante
		if err := materializarCompraPagada(tx, &pago, ResultadoPago{MontoCentavos: pago.MontoCentavos, OcurridoEn: instante}); err != nil {
			return err
		}
		return tx.GuardarResultadoPago(pago)
	})
	if err != nil {
		return SolicitudPago{}, err
	}
	s.avisarResultadoPago(pago, tipoPagoAprobado)
	return pago, nil
}

func (s *Servicio) CancelarPedido(ctx context.Context, q Quien, id string) (SolicitudPago, error) {
	if !identificadorPago.MatchString(id) {
		return SolicitudPago{}, ErrDatosInvalidos
	}
	var pago SolicitudPago
	err := s.Repo.EnTransaccionPago(ctx, func(tx TransaccionResultadoPago) error {
		var err error
		pago, err = tx.BloquearSolicitudPago(id)
		if err != nil {
			return err
		}
		if !q.Administra && (q.ClienteID == 0 || q.ClienteID != pago.ClienteID) {
			return ErrProhibido
		}
		if pago.estadoEn(ahora()) != EstadoPagoPendiente {
			return errorConMensaje(ErrSolicitudPagoEnConflicto, "el pedido ya no tiene este pago pendiente")
		}
		pago.Estado = EstadoPagoAnulado
		pago.MotivoCodigo = "pedido_cancelado"
		return tx.GuardarResultadoPago(pago)
	})
	return pago, err
}

func (s *Servicio) avisarResultadoPago(pago SolicitudPago, tipo string) {
	if s.avisos != nil && pago.ClienteID != 0 {
		aviso := Aviso{Tipo: tipo, PagoID: pago.PagoID, Estado: pago.Estado}
		if pago.CompraID != nil {
			aviso.ID = *pago.CompraID
		}
		s.avisos.Enviar(pago.ClienteID, aviso)
	}
}
