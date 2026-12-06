// Frontera HTTP activa del criterio 3.4. Conserva el contrato recibido;
// las reglas y la persistencia continúan en el servicio existente.
package transporte

import (
	"errors"
	"fidelizacion/internal/fidelizacion"
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
	"time"
)

// API adapta HTTP al servicio; no consulta la base de datos.
type API struct {
	Servicio      *fidelizacion.Servicio
	Autenticacion *fidelizacion.Autenticacion
	DuracionToken time.Duration
}

func SoloRol(rol string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.GetString("rol") != rol {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "su rol no tiene permiso para esta acción"})
			return
		}
		c.Next()
	}
}

func responderError(c *gin.Context, err error) {
	codigo := http.StatusInternalServerError
	switch {
	case errors.Is(err, fidelizacion.ErrDatosInvalidos), errors.Is(err, fidelizacion.ErrEstadoInvalido):
		codigo = http.StatusBadRequest
	case errors.Is(err, fidelizacion.ErrProhibido):
		codigo = http.StatusForbidden
	case errors.Is(err, fidelizacion.ErrNoEncontrado):
		codigo = http.StatusNotFound
	case errors.Is(err, fidelizacion.ErrFacturaDuplicada), errors.Is(err, fidelizacion.ErrSolicitudPagoEnConflicto), errors.Is(err, fidelizacion.ErrCorreoRegistrado):
		codigo = http.StatusConflict
	case errors.Is(err, fidelizacion.ErrTransicionProhibida), errors.Is(err, fidelizacion.ErrPuntosInsuficientes), errors.Is(err, fidelizacion.ErrSucursalInactiva), errors.Is(err, fidelizacion.ErrClienteInactivo):
		codigo = http.StatusUnprocessableEntity
	}
	if codigo == http.StatusInternalServerError {
		c.JSON(codigo, gin.H{"error": "error interno"})
		return
	}
	cuerpo := gin.H{"error": err.Error()}
	var detalle *fidelizacion.ErrorDominio
	if errors.As(err, &detalle) && detalle.Saldo != nil && detalle.Necesarios != nil {
		cuerpo["saldo"] = *detalle.Saldo
		cuerpo["necesarios"] = *detalle.Necesarios
	}
	c.JSON(codigo, cuerpo)
}

func (a *API) RegistrarCliente(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4096)
	var entrada fidelizacion.EntradaRegistro
	if c.ShouldBindJSON(&entrada) != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "envía los datos del registro en formato JSON"})
		return
	}
	clienteID, err := a.Servicio.RegistrarCliente(c.Request.Context(), entrada)
	if err != nil {
		responderError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"cliente_id": clienteID})
}

func idDeRuta(c *gin.Context) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, strconv.IntSize)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id inválido"})
		return 0, false
	}
	return uint(id), true
}

func (a *API) ConsultarPuntos(c *gin.Context) {
	id, ok := idDeRuta(c)
	if !ok {
		return
	}
	resultado, err := a.Servicio.ConsultarPuntos(id, c.GetString("rol"), c.GetUint("cliente_id"))
	if err != nil {
		responderError(c, err)
		return
	}
	c.JSON(http.StatusOK, nuevaConsultaPuntosRespuesta(resultado))
}

func (a *API) ListarRecompensas(c *gin.Context) {
	recompensas, err := a.Servicio.ListarRecompensas()
	if err != nil {
		responderError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"recompensas": nuevasRecompensasRespuesta(recompensas)})
}

func (a *API) ListarSucursales(c *gin.Context) {
	sucursales, err := a.Servicio.ListarSucursales()
	if err != nil {
		responderError(c, err)
		return
	}
	salida := make([]gin.H, 0, len(sucursales))
	for _, sucursal := range sucursales {
		salida = append(salida, gin.H{"id": sucursal.ID, "nombre": sucursal.Nombre})
	}
	c.JSON(http.StatusOK, gin.H{"sucursales": salida})
}

func (a *API) RegistrarCompra(c *gin.Context) {
	var entrada CompraPeticion
	if err := c.ShouldBindJSON(&entrada); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "datos inválidos: cliente_id, sucursal_id, total (> 0) y numero_factura son obligatorios"})
		return
	}
	resultado, err := a.Servicio.RegistrarCompraPor(quienGin(c), entradaCompra(entrada))
	if err != nil {
		responderError(c, err)
		return
	}
	c.JSON(http.StatusCreated, nuevoResultadoCompraRespuesta(resultado))
}

func (a *API) SolicitarCanje(c *gin.Context) {
	var entrada CanjePeticion
	if err := c.ShouldBindJSON(&entrada); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "datos inválidos: recompensa_id y sucursal_id son obligatorios"})
		return
	}
	// fidelizacion.Canje.ClienteID procede del JWT validado, nunca de un cliente_id enviado en JSON.
	canje, err := a.Servicio.SolicitarCanjePor(quienGin(c), entradaCanje(entrada))
	if err != nil {
		responderError(c, err)
		return
	}
	c.JSON(http.StatusCreated, nuevaCanjeRespuesta(canje))
}

func (a *API) ListarCanjes(c *gin.Context) {
	canjes, err := a.Servicio.ListarCanjesPara(quienGin(c), c.Query("estado"))
	if err != nil {
		responderError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"canjes": nuevasCanjesRespuesta(canjes)})
}

type canjePropioRespuesta struct {
	CanjeRespuesta
	RecompensaNombre string `json:"recompensa_nombre"`
}

func (a *API) ListarMisCanjes(c *gin.Context) {
	canjes, err := a.Servicio.ListarCanjesPropios(c.Request.Context(), quienGin(c))
	if err != nil {
		responderError(c, err)
		return
	}
	respuesta := make([]canjePropioRespuesta, len(canjes))
	for i, canje := range canjes {
		respuesta[i] = canjePropioRespuesta{
			CanjeRespuesta:   nuevaCanjeRespuesta(canje.Canje),
			RecompensaNombre: canje.RecompensaNombre,
		}
	}
	c.JSON(http.StatusOK, gin.H{"canjes": respuesta})
}

func (a *API) ObtenerCanje(c *gin.Context) {
	id, ok := idDeRuta(c)
	if !ok {
		return
	}
	canje, err := a.Servicio.VerCanjePara(quienGin(c), id)
	if err != nil {
		responderError(c, err)
		return
	}
	c.JSON(http.StatusOK, nuevaCanjeRespuesta(canje))
}

func (a *API) ActualizarEstadoCanje(c *gin.Context) {
	id, ok := idDeRuta(c)
	if !ok {
		return
	}
	var entrada EstadoCanjePeticion
	if err := c.ShouldBindJSON(&entrada); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "datos inválidos: estado es obligatorio"})
		return
	}
	canje, err := a.Servicio.CambiarEstadoCanjePor(quienGin(c), id, entrada.Estado)
	if err != nil {
		responderError(c, err)
		return
	}
	c.JSON(http.StatusOK, nuevaCanjeRespuesta(canje))
}

func quienGin(c *gin.Context) fidelizacion.Quien {
	return fidelizacion.Quien{ClienteID: c.GetUint("cliente_id"), Administra: c.GetString("rol") == fidelizacion.RolAdministrador}
}
