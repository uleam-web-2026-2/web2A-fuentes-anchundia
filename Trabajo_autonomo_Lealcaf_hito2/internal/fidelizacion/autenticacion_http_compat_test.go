package fidelizacion

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// Compatibilidad para las pruebas del enrutador histórico.
// Middleware es el unico origen de rol y cliente_id para las rutas protegidas.
func (a *Autenticacion) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		partes := strings.Fields(c.GetHeader("Authorization"))
		if len(partes) != 2 || !strings.EqualFold(partes[0], "Bearer") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "se requiere un token Bearer"})
			return
		}
		identidad, err := a.ValidarToken(partes[1])
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": ErrTokenInvalido.Error()})
			return
		}
		c.Set("cuenta_id", identidad.CuentaID)
		c.Set("rol", identidad.Rol)
		c.Set("cliente_id", identidad.ClienteID)
		c.Next()
	}
}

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
	if errors.Is(err, ErrCredencialesInvalidas) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": ErrCredencialesInvalidas.Error()})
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
	c.JSON(http.StatusOK, gin.H{"token": token, "tipo": "Bearer", "expira_en": int(a.Autenticacion.duracion.Seconds()), "rol": cuenta.Rol, "cliente_id": clienteID})
}
