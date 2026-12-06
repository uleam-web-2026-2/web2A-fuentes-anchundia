package fidelizacion

import (
	"context"
	"errors"

	"gorm.io/gorm"
)

func (r *RepositorioGORM) GuardarPagoManual(ctx context.Context, solicitud SolicitudPago) (SolicitudPago, error) {
	return r.guardarIntentoPago(ctx, solicitud, nil)
}

func (r *RepositorioGORM) EnTransaccionPago(ctx context.Context, operacion func(TransaccionResultadoPago) error) error {
	return r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return operacion(&RepositorioGORM{DB: tx})
	})
}

func (r *RepositorioGORM) guardarIntentoPago(ctx context.Context, solicitud SolicitudPago, mensaje *MensajeColaPago) (SolicitudPago, error) {
	err := r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := &RepositorioGORM{DB: tx}
		// Confirmación, cancelación y reintento toman primero el bloqueo del cliente.
		if _, err := repo.Cliente(solicitud.ClienteID, true); err != nil {
			return err
		}
		var anterior SolicitudPago
		err := tx.Where("cliente_id = ? AND solicitud_id = ?", solicitud.ClienteID, solicitud.SolicitudID).
			Order("intento DESC").Take(&anterior).Error
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if err == nil {
			if anterior.Producto != solicitud.Producto || anterior.SucursalID != solicitud.SucursalID {
				return ErrSolicitudPagoEnConflicto
			}
			switch anterior.estadoEn(ahora()) {
			case EstadoPagoPagado, EstadoPagoAnulado:
				return errorConMensaje(ErrSolicitudPagoEnConflicto, "el pedido ya está pagado o cancelado")
			case EstadoPagoVencido:
				if anterior.Estado == EstadoPagoPendiente {
					anterior.Estado = EstadoPagoVencido
					if err := repo.GuardarResultadoPago(anterior); err != nil {
						return err
					}
				}
				solicitud.Intento = anterior.Intento + 1
			default:
				if anterior.Metodo != solicitud.Metodo || anterior.Cupon != solicitud.Cupon || anterior.MedioPrueba != solicitud.MedioPrueba {
					return ErrSolicitudPagoEnConflicto
				}
				solicitud = anterior
				return nil
			}
		}
		if err := tx.Create(&solicitud).Error; err != nil {
			return err
		}
		if mensaje != nil {
			return tx.Create(mensaje).Error
		}
		return nil
	})
	if err != nil {
		return SolicitudPago{}, err
	}
	return solicitud, nil
}
