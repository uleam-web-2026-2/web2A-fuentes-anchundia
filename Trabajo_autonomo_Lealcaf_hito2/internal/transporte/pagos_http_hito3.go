// Frontera HTTP activa del criterio 3.4. Conserva el contrato recibido;
// las reglas y la persistencia continúan en el servicio existente.
package transporte

import (
	"errors"
	"fidelizacion/internal/fidelizacion"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type solicitudPagoPeticion struct {
	SolicitudID   string `json:"solicitud_id" binding:"required"`
	SucursalID    uint   `json:"sucursal_id" binding:"required"`
	Producto      string `json:"producto" binding:"required"`
	Cupon         string `json:"cupon"`
	TarjetaPrueba string `json:"tarjeta_prueba" binding:"required,max=19"`
}

type solicitudPagoRespuesta struct {
	PagoID              string `json:"pago_id"`
	Estado              string `json:"estado"`
	Producto            string `json:"producto"`
	ProductoNombre      string `json:"producto_nombre"`
	SucursalID          uint   `json:"sucursal_id"`
	MontoCentavos       int    `json:"monto_centavos"`
	Moneda              string `json:"moneda"`
	MontoPagadoCentavos *int   `json:"monto_pagado_centavos,omitempty"`
	CompraID            *uint  `json:"compra_id,omitempty"`
	MotivoCodigo        string `json:"motivo_codigo,omitempty"`
}

type solicitudPagoAdministracion struct {
	solicitudPagoRespuesta
	ClienteID uint      `json:"cliente_id"`
	Fecha     time.Time `json:"fecha"`
}

func nuevaSolicitudPagoRespuesta(solicitud fidelizacion.SolicitudPago) solicitudPagoRespuesta {
	return solicitudPagoRespuesta{
		PagoID: solicitud.PagoID, Estado: solicitud.Estado, Producto: solicitud.Producto,
		ProductoNombre: fidelizacion.NombreProductoCompra(solicitud.Producto),
		SucursalID:     solicitud.SucursalID, MontoCentavos: solicitud.MontoCentavos, Moneda: "USD",
		MontoPagadoCentavos: solicitud.MontoPagadoCentavos, CompraID: solicitud.CompraID,
		MotivoCodigo: solicitud.MotivoCodigo,
	}
}

func (a *API) ListarProductosCompra(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"productos": fidelizacion.CatalogoCompra()})
}

func (a *API) ConsultarCuponBienvenida(c *gin.Context) {
	estado, err := a.Servicio.EstadoCuponBienvenida(c.Request.Context(), quienGin(c))
	if err != nil {
		responderError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"estado": estado})
}

func (a *API) SolicitarPagoCompra(c *gin.Context) {
	var entrada solicitudPagoPeticion
	if err := c.ShouldBindJSON(&entrada); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "envía solicitud_id, sucursal_id, producto y tarjeta_prueba"})
		return
	}
	pago, err := a.Servicio.SolicitarPagoCompra(c.Request.Context(), c.GetUint("cliente_id"), fidelizacion.EntradaSolicitudPago{
		SolicitudID: entrada.SolicitudID, SucursalID: entrada.SucursalID, Producto: entrada.Producto,
		Cupon: entrada.Cupon, TarjetaPrueba: entrada.TarjetaPrueba,
	})
	switch {
	case errors.Is(err, fidelizacion.ErrCuponBienvenidaUsado):
		c.JSON(http.StatusConflict, gin.H{"codigo": "cupon_ya_usado", "error": err.Error()})
		return
	case errors.Is(err, fidelizacion.ErrCuponBienvenidaPendiente):
		c.JSON(http.StatusConflict, gin.H{"codigo": "cupon_pendiente", "error": err.Error()})
		return
	}
	if err != nil {
		responderError(c, err)
		return
	}
	c.Header("Location", "/compras/solicitudes/"+pago.PagoID)
	c.JSON(http.StatusAccepted, nuevaSolicitudPagoRespuesta(pago))
}

func (a *API) ObtenerSolicitudPago(c *gin.Context) {
	solicitud, err := a.Servicio.ObtenerSolicitudPago(c.Request.Context(), c.Param("id"), c.GetString("rol"), c.GetUint("cliente_id"))
	if err != nil {
		responderError(c, err)
		return
	}
	c.JSON(http.StatusOK, nuevaSolicitudPagoRespuesta(solicitud))
}

func (a *API) ListarSolicitudesPago(c *gin.Context) {
	solicitudes, err := a.Servicio.ListarSolicitudesPagoPara(quienGin(c), c.Request.Context())
	if err != nil {
		responderError(c, err)
		return
	}
	salida := make([]solicitudPagoAdministracion, 0, len(solicitudes))
	for _, solicitud := range solicitudes {
		salida = append(salida, solicitudPagoAdministracion{
			solicitudPagoRespuesta: nuevaSolicitudPagoRespuesta(solicitud), ClienteID: solicitud.ClienteID, Fecha: solicitud.Fecha,
		})
	}
	c.JSON(http.StatusOK, gin.H{"solicitudes": salida})
}
