// Frontera HTTP activa del criterio 3.4. Conserva el contrato recibido;
// las reglas y la persistencia continúan en el servicio existente.
package transporte

import (
	"errors"
	"fidelizacion/internal/fidelizacion"
	"github.com/gin-gonic/gin"
	"net/http"
)

func (a *API) Login(c *gin.Context) {
	var entrada struct {
		Usuario  string `json:"usuario" binding:"required,max=100"`
		Password string `json:"password" binding:"required,max=72"`
	}
	if c.ShouldBindJSON(&entrada) != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "usuario y password son obligatorios"})
		return
	}
	cuenta, err := a.Autenticacion.IniciarSesion(entrada.Usuario, entrada.Password)
	if errors.Is(err, fidelizacion.ErrCredencialesInvalidas) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": fidelizacion.ErrCredencialesInvalidas.Error()})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error interno"})
		return
	}
	token, err := a.Autenticacion.EmitirToken(cuenta)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error interno"})
		return
	}
	var clienteID uint
	if cuenta.ClienteID != nil {
		clienteID = *cuenta.ClienteID
	}
	c.JSON(http.StatusOK, gin.H{"token": token, "tipo": "Bearer", "expira_en": int(a.DuracionToken.Seconds()), "rol": cuenta.Rol, "cliente_id": clienteID})
}
