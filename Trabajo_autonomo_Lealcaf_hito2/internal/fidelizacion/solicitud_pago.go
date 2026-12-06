package fidelizacion

import (
	"context"
	"crypto/rand"
	"errors"
	"regexp"
	"slices"
	"strings"
	"time"
)

const (
	EstadoPagoPendiente = "pendiente"
	CuponBienvenida     = "BIENVENIDA10"
	tipoPagoSolicitado  = "pago_solicitado"
	comboInicial        = "combo_cafe_pastel"
	precioComboCentavos = 500
	monedaPago          = "USD"
)

var (
	ErrSolicitudPagoEnConflicto = errors.New("la solicitud ya se usó para una compra diferente")
	ErrCuponBienvenidaUsado     = errors.New("Ya usaste el cupón de bienvenida.")
	ErrCuponBienvenidaPendiente = errors.New("El cupón de bienvenida está en un pago pendiente. Espera su resultado o compra sin el cupón.")
	identificadorPago           = regexp.MustCompile("^[A-Za-z0-9_-]{1,64}$")
	codigoCupon                 = regexp.MustCompile("^[A-Z0-9-]{1,32}$")
)

func (s *Servicio) EstadoCuponBienvenida(ctx context.Context, q Quien) (string, error) {
	if q.Administra || q.ClienteID == 0 {
		return "", ErrProhibido
	}
	return s.Repo.EstadoCuponBienvenida(ctx, q.ClienteID)
}

type ProductoCompra struct {
	ID             string `json:"id"`
	Nombre         string `json:"nombre"`
	PrecioCentavos int    `json:"precio_centavos"`
}

var catalogoCompra = []ProductoCompra{
	{ID: comboInicial, Nombre: "Café con pastel", PrecioCentavos: precioComboCentavos},
	{ID: "cafe_solo", Nombre: "Café solo", PrecioCentavos: 200},
	{ID: "pastel_solo", Nombre: "Porción de pastel", PrecioCentavos: 350},
}

func CatalogoCompra() []ProductoCompra {
	return slices.Clone(catalogoCompra)
}

func NombreProductoCompra(id string) string {
	if producto, existe := buscarProductoCompra(id); existe {
		return producto.Nombre
	}
	return id
}

func buscarProductoCompra(id string) (ProductoCompra, bool) {
	for _, producto := range catalogoCompra {
		if producto.ID == id {
			return producto, true
		}
	}
	return ProductoCompra{}, false
}

// SolicitudPago representa una compra aún sin confirmar. No genera puntos.
type SolicitudPago struct {
	PagoID              string    `gorm:"primaryKey;size:64"`
	ClienteID           uint      `gorm:"not null;uniqueIndex:ux_solicitud_pago_cliente_ref,priority:1"`
	SolicitudID         string    `gorm:"not null;size:64;uniqueIndex:ux_solicitud_pago_cliente_ref,priority:2"`
	SucursalID          uint      `gorm:"not null"`
	Producto            string    `gorm:"not null;size:64"`
	MontoCentavos       int       `gorm:"not null"`
	Cupon               string    `gorm:"not null;size:32"`
	MedioPrueba         string    `gorm:"not null;size:24"`
	Estado              string    `gorm:"not null;size:16"`
	Fecha               time.Time `gorm:"not null;index"`
	MontoPagadoCentavos *int
	CompraID            *uint
	MotivoCodigo        string `gorm:"size:32"`
}

func (SolicitudPago) TableName() string { return "solicitudes_pago" }

type EntradaSolicitudPago struct {
	SolicitudID   string
	SucursalID    uint
	Producto      string
	Cupon         string
	TarjetaPrueba string
}

// EventoPagoSolicitado es el contrato que consumirá el servicio de Pagos.
type EventoPagoSolicitado struct {
	Version       int       `json:"version"`
	EventoID      string    `json:"event_id"`
	Tipo          string    `json:"tipo"`
	PagoID        string    `json:"pago_id"`
	MontoCentavos int       `json:"monto_centavos"`
	Moneda        string    `json:"moneda"`
	Cupon         string    `json:"cupon"`
	MedioPrueba   string    `json:"medio_prueba"`
	OcurridoEn    time.Time `json:"ocurrido_en"`
}

func medioPagoSimulado(tarjeta string) (string, bool) {
	switch strings.ReplaceAll(strings.TrimSpace(tarjeta), " ", "") {
	case "4242424242424242":
		return "aprobacion", true
	case "4000000000000002":
		return "rechazo", true
	default:
		return "", false
	}
}

func (s *Servicio) SolicitarPagoCompra(ctx context.Context, clienteID uint, entrada EntradaSolicitudPago) (SolicitudPago, error) {
	if clienteID == 0 || entrada.SucursalID == 0 || !identificadorPago.MatchString(entrada.SolicitudID) {
		return SolicitudPago{}, ErrDatosInvalidos
	}
	producto, existe := buscarProductoCompra(entrada.Producto)
	if !existe {
		return SolicitudPago{}, errorConMensaje(ErrDatosInvalidos, "producto no disponible")
	}
	cupon := strings.ToUpper(strings.TrimSpace(entrada.Cupon))
	if cupon != "" && !codigoCupon.MatchString(cupon) {
		return SolicitudPago{}, errorConMensaje(ErrDatosInvalidos, "cupón inválido")
	}
	medio, ok := medioPagoSimulado(entrada.TarjetaPrueba)
	if !ok {
		return SolicitudPago{}, errorConMensaje(ErrDatosInvalidos, "usa una de las tarjetas de prueba del taller")
	}

	cliente, err := s.Repo.Cliente(clienteID, false)
	if err != nil {
		return SolicitudPago{}, err
	}
	if !cliente.Activo {
		return SolicitudPago{}, ErrClienteInactivo
	}
	if err := s.sucursalActiva(entrada.SucursalID); err != nil {
		return SolicitudPago{}, err
	}

	solicitud := SolicitudPago{
		PagoID: rand.Text(), ClienteID: clienteID, SolicitudID: entrada.SolicitudID,
		SucursalID: entrada.SucursalID, Producto: producto.ID, MontoCentavos: producto.PrecioCentavos,
		Cupon: cupon, MedioPrueba: medio, Estado: EstadoPagoPendiente, Fecha: ahora().UTC(),
	}
	evento := EventoPagoSolicitado{
		Version: 1, EventoID: rand.Text(), Tipo: tipoPagoSolicitado, PagoID: solicitud.PagoID,
		MontoCentavos: solicitud.MontoCentavos, Moneda: monedaPago, Cupon: solicitud.Cupon,
		MedioPrueba: solicitud.MedioPrueba, OcurridoEn: solicitud.Fecha,
	}
	guardada, err := s.Repo.GuardarSolicitudPago(ctx, solicitud, evento)
	if err != nil {
		return SolicitudPago{}, err
	}
	if guardada.Producto != solicitud.Producto || guardada.SucursalID != solicitud.SucursalID ||
		guardada.Cupon != solicitud.Cupon || guardada.MedioPrueba != solicitud.MedioPrueba {
		return SolicitudPago{}, ErrSolicitudPagoEnConflicto
	}
	return guardada, nil
}

func (s *Servicio) ObtenerSolicitudPago(ctx context.Context, pagoID, rol string, clienteID uint) (SolicitudPago, error) {
	if !identificadorPago.MatchString(pagoID) {
		return SolicitudPago{}, ErrDatosInvalidos
	}
	if rol != RolAdministrador && (rol != RolCliente || clienteID == 0) {
		return SolicitudPago{}, ErrProhibido
	}
	solicitud, err := s.Repo.BuscarSolicitudPago(ctx, pagoID)
	if err != nil {
		return SolicitudPago{}, err
	}
	if rol == RolCliente && solicitud.ClienteID != clienteID {
		return SolicitudPago{}, ErrProhibido
	}
	return solicitud, nil
}

func (s *Servicio) ListarSolicitudesPago(ctx context.Context) ([]SolicitudPago, error) {
	return s.Repo.ListarSolicitudesPago(ctx)
}
