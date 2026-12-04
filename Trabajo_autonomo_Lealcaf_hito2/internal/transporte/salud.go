package transporte

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func Salud(ping func(context.Context) error) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancelar := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancelar()
		if err := ping(ctx); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"estado": "sin conexión"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"estado": "ok"})
	}
}
