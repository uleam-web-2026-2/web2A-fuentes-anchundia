package fidelizacion

import (
	"context"
	"encoding/json"
	"time"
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

func (r *RepositorioGORM) GuardarSolicitudPago(ctx context.Context, solicitud SolicitudPago, evento EventoPagoSolicitado) (SolicitudPago, error) {
	datos, err := json.Marshal(evento)
	if err != nil {
		return SolicitudPago{}, err
	}

	mensaje := MensajeColaPago{ID: evento.EventoID, Tipo: evento.Tipo, Datos: string(datos), CreadoEn: evento.OcurridoEn}
	return r.guardarIntentoPago(ctx, solicitud, &mensaje)
}

func (r *RepositorioGORM) BuscarSolicitudPago(ctx context.Context, pagoID string) (SolicitudPago, error) {
	var solicitud SolicitudPago
	db := r.DB.WithContext(ctx)
	if err := db.Where("pago_id = ?", pagoID).Take(&solicitud).Error; err != nil {
		return SolicitudPago{}, errorRegistro(err, "solicitud de pago")
	}
	// El intento anterior sigue consultable, con el estado actual del pedido.
	if solicitud.Estado == EstadoPagoVencido {
		var ultimo SolicitudPago
		if err := db.Select("estado").Where("cliente_id = ? AND solicitud_id = ?", solicitud.ClienteID, solicitud.SolicitudID).
			Order("intento DESC").Take(&ultimo).Error; err != nil {
			return SolicitudPago{}, err
		}
		solicitud.estadoPedidoActual = ultimo.EstadoPedido()
	}
	return solicitud, nil
}

func (r *RepositorioGORM) ListarSolicitudesPago(ctx context.Context) ([]SolicitudPago, error) {
	solicitudes := make([]SolicitudPago, 0)
	db := r.DB.WithContext(ctx)
	posterior := db.Table("solicitudes_pago AS otro").Select("1").
		Where("otro.cliente_id = solicitudes_pago.cliente_id AND otro.solicitud_id = solicitudes_pago.solicitud_id AND otro.intento > solicitudes_pago.intento")
	err := db.Where("NOT EXISTS (?)", posterior).Order("fecha DESC, pago_id DESC").Limit(50).Find(&solicitudes).Error
	instante := ahora()
	for i := range solicitudes {
		solicitudes[i].Estado = solicitudes[i].estadoEn(instante)
	}
	return solicitudes, err
}
