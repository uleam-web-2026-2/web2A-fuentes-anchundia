package transporte

import (
	"fidelizacion/internal/fidelizacion"
	"github.com/gin-gonic/gin"
	"net/http"
)

func (a *API) RegistrarClientePresencial(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4096)
	var e fidelizacion.EntradaClientePresencial
	if c.ShouldBindJSON(&e) != nil {
		c.JSON(400, gin.H{"error": "envía solicitud_id, nombre y teléfono"})
		return
	}
	id, err := a.Servicio.RegistrarClientePresencial(c.Request.Context(), quienGin(c), e)
	if err != nil {
		responderError(c, err)
		return
	}
	c.JSON(201, gin.H{"cliente_id": id})
}

func (a *API) BuscarClientesPresenciales(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4096)
	var entrada struct {
		Telefono string `json:"telefono"`
	}
	if c.ShouldBindJSON(&entrada) != nil {
		responderError(c, fidelizacion.ErrDatosInvalidos)
		return
	}
	clientes, err := a.Servicio.BuscarClientesPresenciales(c.Request.Context(), quienGin(c), entrada.Telefono)
	if err != nil {
		responderError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"clientes": clientes})
}
func (a *API) CanjearEnMostrador(c *gin.Context) {
	id, ok := idDeRuta(c)
	if !ok {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4096)
	var e fidelizacion.EntradaCanjeMostrador
	if c.ShouldBindJSON(&e) != nil {
		c.JSON(400, gin.H{"error": "envía solicitud_id, recompensa_id, sucursal_id y puntos_esperados"})
		return
	}
	canje, repetido, err := a.Servicio.CanjearEnMostrador(c.Request.Context(), quienGin(c), id, e)
	if err != nil {
		responderError(c, err)
		return
	}
	codigo := http.StatusCreated
	if repetido {
		codigo = http.StatusOK
	}
	c.JSON(codigo, nuevaCanjeRespuesta(canje))
}
