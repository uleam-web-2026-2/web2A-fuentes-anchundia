package fidelizacion

import (
	"context"
	"encoding/json"
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// ConsumirResultadoPago mantiene el resultado, la compra y los puntos en la misma
// transacción que confirma haber procesado el mensaje.
func (r *RepositorioGORM) ConsumirResultadoPago(ctx context.Context, aplicar func(TransaccionResultadoPago, ResultadoPago) error) (bool, error) {
	var procesado bool
	err := r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var mensaje MensajeColaPago
		consulta := tx.Where("tipo IN ? AND procesado_en IS NULL", []string{tipoPagoAprobado, tipoPagoRechazado}).Order("creado_en, id")
		if tx.Dialector.Name() == "postgres" {
			consulta = consulta.Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"})
		}
		if err := consulta.Take(&mensaje).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil
			}
			return err
		}
		var resultado ResultadoPago
		if err := json.Unmarshal([]byte(mensaje.Datos), &resultado); err != nil ||
			resultado.EventoID != mensaje.ID || resultado.Tipo != mensaje.Tipo {
			return errResultadoPagoInvalido
		}
		if err := aplicar(&RepositorioGORM{DB: tx}, resultado); err != nil {
			return err
		}
		marcar := tx.Model(&MensajeColaPago{}).
			Where("id = ? AND procesado_en IS NULL", mensaje.ID).
			Update("procesado_en", ahora().UTC())
		if marcar.Error != nil {
			return marcar.Error
		}
		if marcar.RowsAffected != 1 {
			return ErrTransicionProhibida
		}
		procesado = true
		return nil
	})
	return procesado && err == nil, err
}

func (r *RepositorioGORM) BloquearSolicitudPago(pagoID string) (SolicitudPago, error) {
	var solicitud SolicitudPago
	consulta := r.DB
	if r.DB.Dialector.Name() == "postgres" {
		consulta = consulta.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	err := consulta.Where("pago_id = ?", pagoID).Take(&solicitud).Error
	return solicitud, errorRegistro(err, "solicitud de pago")
}

func (r *RepositorioGORM) GuardarResultadoPago(solicitud SolicitudPago) error {
	cambio := r.DB.Model(&SolicitudPago{}).
		Where("pago_id = ? AND estado = ?", solicitud.PagoID, EstadoPagoPendiente).
		Updates(map[string]any{
			"estado":                solicitud.Estado,
			"monto_pagado_centavos": solicitud.MontoPagadoCentavos,
			"compra_id":             solicitud.CompraID,
			"motivo_codigo":         solicitud.MotivoCodigo,
		})
	if cambio.Error != nil {
		return cambio.Error
	}
	if cambio.RowsAffected != 1 {
		return ErrTransicionProhibida
	}
	return nil
}
