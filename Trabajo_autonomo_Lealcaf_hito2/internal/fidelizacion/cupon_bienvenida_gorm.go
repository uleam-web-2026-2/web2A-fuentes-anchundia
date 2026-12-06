package fidelizacion

import (
	"context"
	"errors"

	"gorm.io/gorm"
)

func (r *RepositorioGORM) GuardarSolicitudPago(ctx context.Context, solicitud SolicitudPago, evento EventoPagoSolicitado) (SolicitudPago, error) {
	if solicitud.Cupon != CuponBienvenida {
		return r.guardarSolicitudPago(ctx, solicitud, evento)
	}
	var guardada SolicitudPago
	err := r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := &RepositorioGORM{DB: tx}
		// Las solicitudes con cupón del mismo cliente se registran en serie.
		if _, err := repo.Cliente(solicitud.ClienteID, true); err != nil {
			return err
		}
		err := tx.Where("cliente_id = ? AND solicitud_id = ?", solicitud.ClienteID, solicitud.SolicitudID).
			Order("fecha DESC").Take(&guardada).Error
		if err == nil && guardada.Cupon == CuponBienvenida {
			// Repetir la misma solicitud recupera su resultado, aun si ya se pagó.
			return nil
		}
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		estado, err := repo.EstadoCuponBienvenida(ctx, solicitud.ClienteID)
		if err != nil {
			return err
		}
		switch estado {
		case "usado":
			return ErrCuponBienvenidaUsado
		case "pendiente":
			return ErrCuponBienvenidaPendiente
		}
		guardada, err = repo.guardarSolicitudPago(ctx, solicitud, evento)
		return err
	})
	if err != nil {
		return SolicitudPago{}, err
	}
	return guardada, nil
}

func (r *RepositorioGORM) EstadoCuponBienvenida(ctx context.Context, clienteID uint) (string, error) {
	var estados []string
	err := r.DB.WithContext(ctx).Model(&SolicitudPago{}).
		Where("cliente_id = ? AND cupon = ? AND estado IN ?", clienteID, CuponBienvenida,
			[]string{EstadoPagoPagado, EstadoPagoPendiente}).
		Distinct().Pluck("estado", &estados).Error
	if err != nil {
		return "", err
	}
	for _, estado := range estados {
		if estado == EstadoPagoPagado {
			return "usado", nil
		}
	}
	if len(estados) > 0 {
		return "pendiente", nil
	}
	return "disponible", nil
}
