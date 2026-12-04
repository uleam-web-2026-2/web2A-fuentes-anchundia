package transporte

import (
	"fidelizacion/internal/fidelizacion"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func LimitarLogin() gin.HandlerFunc {
	limite := fidelizacion.NuevoLimiteLogin()
	return func(c *gin.Context) {

		ip, err := ipDeUsuario(c.Request)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "IP de conexión inválida"})
			return
		}
		remaining, retry := limite.Contar(ip)
		c.Header("X-Ratelimit-Limit", "5")
		c.Header("X-Ratelimit-Remaining", strconv.Itoa(remaining))
		if retry > 0 {
			c.Header("Retry-After", strconv.Itoa(retry))
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"error": "demasiados intentos de inicio de sesión"})
			return
		}
		c.Next()
	}
}
