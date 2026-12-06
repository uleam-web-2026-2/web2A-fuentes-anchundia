package fidelizacion

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// ConsumirResultadoPago mantiene el resultado, la compra y los puntos en la misma
// transacción que confirma haber procesado el mensaje.
func (r *RepositorioGORM) ConsumirResultadoPago(ctx context.Context, aplicar func(TransaccionResultadoPago, ResultadoPago) error) (bool, error) {
	var procesado bool
	var descartado bool
	var eventoID string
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
		eventoID = mensaje.ID
		if err := json.Unmarshal([]byte(mensaje.Datos), &resultado); err != nil ||
			resultado.EventoID != mensaje.ID || resultado.Tipo != mensaje.Tipo {
			descartado = true
		}
		if !descartado {
			var solicitudes int64
			if err := tx.Model(&SolicitudPago{}).Where("pago_id = ?", resultado.PagoID).Count(&solicitudes).Error; err != nil {
				return err
			}
			descartado = solicitudes == 0
		}
		if !descartado {
			// Un savepoint revierte cualquier escritura del callback antes de
			// descartar un mensaje irrecuperable. Los fallos de base se reintentan.
			err := tx.Transaction(func(operacion *gorm.DB) error {
				return aplicar(&RepositorioGORM{DB: operacion}, resultado)
			})
			if errors.Is(err, errResultadoPagoInvalido) {
				descartado = true
			} else if err != nil {
				return err
			}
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
	if err == nil && descartado {
		slog.Warn("resultado de pago descartado: contrato inválido o solicitud inexistente", "evento_id", eventoID, "resultado", "descartado")
	}
	return procesado && err == nil, err
}

func (r *RepositorioGORM) BloquearSolicitudPago(pagoID string) (SolicitudPago, error) {
	var solicitud SolicitudPago
	if err := r.DB.Select("cliente_id").Where("pago_id = ?", pagoID).Take(&solicitud).Error; err != nil {
		return SolicitudPago{}, errorRegistro(err, "solicitud de pago")
	}
	if _, err := r.Cliente(solicitud.ClienteID, true); err != nil {
		return SolicitudPago{}, err
	}
	consulta := r.DB
	if r.DB.Dialector.Name() == "postgres" {
		consulta = consulta.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	err := consulta.Where("pago_id = ?", pagoID).Take(&solicitud).Error
	return solicitud, errorRegistro(err, "solicitud de pago")
}

func (r *RepositorioGORM) GuardarResultadoPago(solicitud SolicitudPago) error {
	datos := map[string]any{
		"estado":                solicitud.Estado,
		"monto_pagado_centavos": solicitud.MontoPagadoCentavos,
		"compra_id":             solicitud.CompraID,
		"motivo_codigo":         solicitud.MotivoCodigo,
	}
	if solicitud.Comprobante != "" {
		datos["comprobante"] = solicitud.Comprobante
	}
	cambio := r.DB.Model(&SolicitudPago{}).
		Where("pago_id = ? AND estado = ?", solicitud.PagoID, EstadoPagoPendiente).
		Updates(datos)
	if cambio.Error != nil {
		return cambio.Error
	}
	if cambio.RowsAffected != 1 {
		return ErrTransicionProhibida
	}
	return nil
}
