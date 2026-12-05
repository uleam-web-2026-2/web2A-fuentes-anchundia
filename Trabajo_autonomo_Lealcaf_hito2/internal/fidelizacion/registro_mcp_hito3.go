package fidelizacion

import (
	"github.com/gin-gonic/gin"
)

// OcultarTokenMCP debe ir antes del Logger en el arranque autorizado.
// El token se traduce a Bearer y se quita de la dirección antes de registrarla.
func OcultarTokenMCP() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.URL.Path == "/mcp" {
			q := c.Request.URL.Query()
			if token := q.Get("token"); token != "" {
				if c.Request.Header.Get("Authorization") == "" {
					c.Request.Header.Set("Authorization", "Bearer "+token)
				}
				q.Del("token")
				c.Request.URL.RawQuery = q.Encode()
			}
		}
		c.Next()
	}
}
