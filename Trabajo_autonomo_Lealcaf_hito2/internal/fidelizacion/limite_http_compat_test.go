package fidelizacion

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// LimitarLogin mantiene una ventana móvil por IP de conexión en este proceso.
func LimitarLogin() gin.HandlerFunc {
	return nuevoLimiteLogin(time.Now).middleware
}

func (l *limiteLogin) middleware(c *gin.Context) {

	ip, err := IPDeUsuario(c.Request)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "IP de conexión inválida"})
		return
	}
	remaining, retry := l.contar(ip)
	c.Header("X-Ratelimit-Limit", "5")
	c.Header("X-Ratelimit-Remaining", strconv.Itoa(remaining))
	if retry > 0 {
		c.Header("Retry-After", strconv.Itoa(retry))
		c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"error": "demasiados intentos de inicio de sesión"})
		return
	}
	c.Next()
}
