package fidelizacion

import (
	"context"
	"encoding/json"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// MensajeColaPago publica el evento sin compartir las tablas de negocio con Pagos.
type MensajeColaPago struct {
	ID          string    `gorm:"primaryKey;size:64"`
	Tipo        string    `gorm:"not null;size:32;index"`
	Datos       string    `gorm:"not null;type:text"`
	CreadoEn    time.Time `gorm:"not null;index"`
	ProcesadoEn *time.Time
}

func (MensajeColaPago) TableName() string { return "eventos_pago" }

func (r *RepositorioGORM) guardarSolicitudPago(ctx context.Context, solicitud SolicitudPago, evento EventoPagoSolicitado) (SolicitudPago, error) {
	datos, err := json.Marshal(evento)
	if err != nil {
		return SolicitudPago{}, err
	}

	// Una falla de la cola deshace la solicitud. Un reintento no crea otro mensaje.
	err = r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		insercion := tx.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "cliente_id"}, {Name: "solicitud_id"}},
			DoNothing: true,
		}).Create(&solicitud)
		if insercion.Error != nil {
			return insercion.Error
		}
		if insercion.RowsAffected == 0 {
			clienteID, solicitudID := solicitud.ClienteID, solicitud.SolicitudID
			solicitud = SolicitudPago{}
			return tx.Where("cliente_id = ? AND solicitud_id = ?", clienteID, solicitudID).Take(&solicitud).Error
		}
		mensaje := MensajeColaPago{ID: evento.EventoID, Tipo: evento.Tipo, Datos: string(datos), CreadoEn: evento.OcurridoEn}
		return tx.Create(&mensaje).Error
	})
	if err != nil {
		return SolicitudPago{}, err
	}
	return solicitud, nil
}

func (r *RepositorioGORM) BuscarSolicitudPago(ctx context.Context, pagoID string) (SolicitudPago, error) {
	var solicitud SolicitudPago
	err := r.DB.WithContext(ctx).Where("pago_id = ?", pagoID).Take(&solicitud).Error
	return solicitud, errorRegistro(err, "solicitud de pago")
}

func (r *RepositorioGORM) ListarSolicitudesPago(ctx context.Context) ([]SolicitudPago, error) {
	solicitudes := make([]SolicitudPago, 0)
	err := r.DB.WithContext(ctx).Order("fecha DESC, pago_id DESC").Limit(50).Find(&solicitudes).Error
	return solicitudes, err
}
