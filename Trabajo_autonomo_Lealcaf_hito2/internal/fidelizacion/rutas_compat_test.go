// Adaptador del recorrido histórico. La API de producción se registra en transporte.
package fidelizacion

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// ConfigurarRutas define token y permisos en un solo lugar.
func ConfigurarRutas(r *gin.Engine, db *gorm.DB, auth *Autenticacion) {
	ConfigurarRutasConRepositorio(r, &RepositorioGORM{DB: db}, auth)
}

// ConfigurarRutasConRepositorio conecta las rutas con el repositorio del servicio.
func ConfigurarRutasConRepositorio(r *gin.Engine, repo Repositorio, auth *Autenticacion) *Servicio {
	avisos := NuevosAvisos(auth)
	servicio := &Servicio{Repo: repo}
	servicio.AvisarCon(avisos)
	servicio.AvisarNuevosCon(avisos)
	a := &API{Servicio: servicio, Autenticacion: auth}
	r.GET("/ws", avisos.Conectar)
	r.POST("/login", LimitarLogin(), a.Login)
	r.POST("/registro", a.RegistrarCliente)
	g := r.Group("", auth.Middleware())
	g.GET("/clientes/:id/puntos", a.ConsultarPuntos)
	g.GET("/recompensas", a.ListarRecompensas)
	g.GET("/sucursales", a.ListarSucursales)
	g.POST("/compras", SoloRol(RolAdministrador), a.RegistrarCompra)
	g.POST("/compras/solicitudes", SoloRol(RolCliente), a.SolicitarPagoCompra)
	g.GET("/compras/solicitudes", SoloRol(RolAdministrador), a.ListarSolicitudesPago)
	g.GET("/compras/solicitudes/:id", a.ObtenerSolicitudPago)
	g.POST("/canjes", SoloRol(RolCliente), a.SolicitarCanje)
	g.GET("/canjes", SoloRol(RolAdministrador), a.ListarCanjes)
	g.GET("/canjes/:id", a.ObtenerCanje)
	g.PATCH("/canjes/:id/estado", SoloRol(RolAdministrador), a.ActualizarEstadoCanje)
	return servicio
}
