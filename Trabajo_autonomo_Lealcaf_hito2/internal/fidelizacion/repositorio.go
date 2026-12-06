package fidelizacion

import "context"

// Repositorio declara lo que usa el servicio, sin depender de una base concreta.
type Repositorio interface {
	CrearClientePresencial(context.Context, Cliente) (uint, error)
	ClientesPresencialesPorTelefono(context.Context, []string) ([]CoincidenciaClientePresencial, error)
	EnMostrador(context.Context, func(TransaccionMostrador) error) error
	CrearCuentaCliente(ctx context.Context, cliente Cliente, passwordHash string) (uint, error)
	EstadoCuponBienvenida(ctx context.Context, clienteID uint) (string, error)
	Cliente(id uint, bloquear bool) (Cliente, error)
	Sucursal(id uint) (Sucursal, error)
	SucursalesActivas() ([]Sucursal, error)
	RecompensaActiva(id uint) (Recompensa, error)
	Saldo(clienteID uint) (int, error)
	Movimientos(clienteID uint) ([]MovimientoPuntos, error)
	RecompensasActivas() ([]Recompensa, error)
	ExisteFactura(numero string) (bool, error)
	CrearCompra(compra *Compra) error
	GuardarSolicitudPago(ctx context.Context, solicitud SolicitudPago, evento EventoPagoSolicitado) (SolicitudPago, error)
	BuscarSolicitudPago(ctx context.Context, pagoID string) (SolicitudPago, error)
	ListarSolicitudesPago(ctx context.Context) ([]SolicitudPago, error)
	ConsumirResultadoPago(ctx context.Context, aplicar func(TransaccionResultadoPago, ResultadoPago) error) (bool, error)
	CrearMovimiento(movimiento *MovimientoPuntos) error
	CrearCanje(canje *Canje) error
	Canjes(estado string) ([]Canje, error)
	CanjesDeCliente(ctx context.Context, clienteID uint) ([]CanjePropio, error)
	Canje(id uint, bloquear bool) (Canje, error)
	CambiarEstadoCanje(id uint, desde, hasta string) error
	EnTransaccion(operacion func(RepositorioTransaccion) error) error
}

// TransaccionResultadoPago reúne las escrituras que confirman un resultado.
type TransaccionResultadoPago interface {
	Cliente(id uint, bloquear bool) (Cliente, error)
	BloquearSolicitudPago(pagoID string) (SolicitudPago, error)
	CrearCompra(compra *Compra) error
	CrearMovimiento(movimiento *MovimientoPuntos) error
	GuardarResultadoPago(solicitud SolicitudPago) error
}

// RepositorioTransaccion limita el callback a las operaciones de los dos casos
// atómicos. Cada adaptador las ejecuta sobre su propia transacción.
type RepositorioTransaccion interface {
	Cliente(id uint, bloquear bool) (Cliente, error)
	Sucursal(id uint) (Sucursal, error)
	Saldo(clienteID uint) (int, error)
	ExisteFactura(numero string) (bool, error)
	CrearCompra(compra *Compra) error
	CrearMovimiento(movimiento *MovimientoPuntos) error
	Canje(id uint, bloquear bool) (Canje, error)
	CambiarEstadoCanje(id uint, desde, hasta string) error
}
