package transporte

import (
	"fidelizacion/internal/fidelizacion"
	"net/http"

	"github.com/gin-gonic/gin"
)

type peticionPagoManual struct {
	SolicitudID string `json:"solicitud_id" binding:"required"`
	SucursalID  uint   `json:"sucursal_id" binding:"required"`
	Producto    string `json:"producto" binding:"required"`
}

func (a *API) solicitarPagoManual(metodo string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4096)
		var entrada peticionPagoManual
		if err := c.ShouldBindJSON(&entrada); err != nil {
			responderError(c, fidelizacion.ErrDatosInvalidos)
			return
		}
		pago, err := a.Servicio.SolicitarPagoManual(c.Request.Context(), quienGin(c), fidelizacion.EntradaSolicitudPago{
			SolicitudID: entrada.SolicitudID,
			SucursalID:  entrada.SucursalID,
			Producto:    entrada.Producto,
		}, metodo)
		if err != nil {
			responderError(c, err)
			return
		}
		c.Header("Location", "/compras/solicitudes/"+pago.PagoID)
		c.JSON(http.StatusAccepted, nuevaSolicitudPagoRespuesta(pago))
	}
}

func (a *API) ConfirmarEfectivo(c *gin.Context) {
	pago, err := a.Servicio.ConfirmarEfectivo(c.Request.Context(), quienGin(c), c.Param("id"))
	if err != nil {
		responderError(c, err)
		return
	}
	c.JSON(http.StatusOK, nuevaSolicitudPagoRespuesta(pago))
}

func (a *API) ConfirmarDeUna(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4096)
	var entrada struct {
		Comprobante string `json:"comprobante"`
	}
	if err := c.ShouldBindJSON(&entrada); err != nil {
		responderError(c, fidelizacion.ErrDatosInvalidos)
		return
	}
	pago, err := a.Servicio.ConfirmarDeUna(c.Request.Context(), quienGin(c), c.Param("id"), entrada.Comprobante)
	if err != nil {
		responderError(c, err)
		return
	}
	c.JSON(http.StatusOK, nuevaSolicitudPagoRespuesta(pago))
}

func (a *API) CancelarPedido(c *gin.Context) {
	pago, err := a.Servicio.CancelarPedido(c.Request.Context(), quienGin(c), c.Param("id"))
	if err != nil {
		responderError(c, err)
		return
	}
	c.JSON(http.StatusOK, nuevaSolicitudPagoRespuesta(pago))
}
