// Frontera HTTP activa del criterio 3.4. Conserva el contrato recibido;
// las reglas y la persistencia continúan en el servicio existente.
package transporte

import (
	"fidelizacion/internal/fidelizacion"
	"github.com/gin-gonic/gin"
	"time"
)

func RegistrarREST(r *gin.Engine, servicio *fidelizacion.Servicio, auth *fidelizacion.Autenticacion, avisos *fidelizacion.Avisos, ttl time.Duration) {
	a := &API{Servicio: servicio, Autenticacion: auth, DuracionToken: ttl}
	r.GET("/ws", conectarAvisos(auth, avisos))
	r.POST("/login", LimitarLogin(), a.Login)
	r.POST("/registro", a.RegistrarCliente)
	g := r.Group("", Autenticar(auth))
	g.GET("/clientes/:id/puntos", a.ConsultarPuntos)
	g.GET("/recompensas", a.ListarRecompensas)
	g.GET("/sucursales", a.ListarSucursales)
	g.GET("/productos", SoloRol(fidelizacion.RolCliente), a.ListarProductosCompra)
	g.POST("/compras", SoloRol(fidelizacion.RolAdministrador), a.RegistrarCompra)
	g.POST("/compras/solicitudes", SoloRol(fidelizacion.RolCliente), a.SolicitarPagoCompra)
	g.GET("/compras/solicitudes", SoloRol(fidelizacion.RolAdministrador), a.ListarSolicitudesPago)
	g.GET("/compras/solicitudes/:id", a.ObtenerSolicitudPago)
	g.POST("/compras/solicitudes/efectivo", SoloRol(fidelizacion.RolCliente), a.solicitarPagoManual(fidelizacion.MetodoEfectivo))
	g.POST("/compras/solicitudes/deuna", SoloRol(fidelizacion.RolCliente), a.solicitarPagoManual(fidelizacion.MetodoDeUna))
	g.POST("/compras/solicitudes/:id/confirmar-efectivo", SoloRol(fidelizacion.RolAdministrador), a.ConfirmarEfectivo)
	g.POST("/compras/solicitudes/:id/confirmar-deuna", SoloRol(fidelizacion.RolAdministrador), a.ConfirmarDeUna)
	g.POST("/compras/solicitudes/:id/cancelar", a.CancelarPedido)
	g.POST("/canjes", SoloRol(fidelizacion.RolCliente), a.SolicitarCanje)
	g.GET("/canjes", SoloRol(fidelizacion.RolAdministrador), a.ListarCanjes)
	g.GET("/canjes/:id", a.ObtenerCanje)
	g.PATCH("/canjes/:id/estado", SoloRol(fidelizacion.RolAdministrador), a.ActualizarEstadoCanje)
}
