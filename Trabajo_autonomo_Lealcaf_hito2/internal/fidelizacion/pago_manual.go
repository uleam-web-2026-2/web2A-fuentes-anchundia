package fidelizacion

import (
	"context"
	"time"
)

const (
	MetodoTarjeta     = "tarjeta"
	MetodoEfectivo    = "efectivo"
	EstadoPagoVencido = "vencida"
	EstadoPagoAnulado = "anulada"
)

func (p SolicitudPago) VenceEn() *time.Time {
	if p.Metodo != MetodoEfectivo {
		return nil
	}
	vence := p.Fecha.Add(2 * time.Hour)
	return &vence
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

func (s *Servicio) SolicitarEfectivo(ctx context.Context, q Quien, entrada EntradaSolicitudPago) (SolicitudPago, error) {
	if q.Administra || q.ClienteID == 0 {
		return SolicitudPago{}, ErrProhibido
	}
	if entrada.Cupon != "" {
		return SolicitudPago{}, errorConMensaje(ErrDatosInvalidos, "el cupón se aplica en el pago con tarjeta")
	}
	p, err := s.prepararSolicitudPago(q.ClienteID, entrada, MetodoEfectivo)
	if err != nil {
		return SolicitudPago{}, err
	}
	return s.Repo.GuardarPagoManual(ctx, p)
}

func (s *Servicio) ConfirmarEfectivo(ctx context.Context, q Quien, id string) (SolicitudPago, error) {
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
		if pago.Metodo != MetodoEfectivo {
			return errorConMensaje(ErrSolicitudPagoEnConflicto, "este pago no es en efectivo")
		}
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
