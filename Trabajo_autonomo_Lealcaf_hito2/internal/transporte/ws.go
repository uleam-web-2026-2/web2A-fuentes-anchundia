package transporte

import (
	"fidelizacion/internal/fidelizacion"

	"context"
	"net/http"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/gin-gonic/gin"
)

// Conectar valida la sesión antes de Accept, fuera del guardia Bearer.
func conectarAvisos(tokens validadorSesion, avisos *fidelizacion.Avisos) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetString("token_ws")
		if token == "" {
			token = c.Query("token")
		}
		id, err := tokens.ValidarToken(token)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "sin sesión: token ausente, inválido o vencido"})
			return
		}
		conn, err := websocket.Accept(c.Writer, c.Request, &websocket.AcceptOptions{OriginPatterns: fidelizacion.OrigenesFront()})
		if err != nil {
			return
		}
		defer conn.CloseNow()
		canal, quitar := avisos.Suscribir(id)
		defer quitar()
		ctx := conn.CloseRead(context.Background())
		tick := time.NewTicker(30 * time.Second)
		defer tick.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case av := <-canal:
				writeCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
				err := wsjson.Write(writeCtx, conn, av)
				cancel()
				if err != nil {
					return
				}
			case <-tick.C:
				pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
				err := conn.Ping(pingCtx)
				cancel()
				if err != nil {
					return
				}
			}
		}
	}
}

// OcultarTokenWS evita que Gin escriba una credencial en el log desde el origen.
// El JWT original solo vive en el contexto de esta petición.
func OcultarTokenWS() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.URL.Path == "/ws" {
			q := c.Request.URL.Query()
			if q.Has("token") {
				c.Set("token_ws", q.Get("token"))
				q.Set("token", "BORRADO")
				c.Request.URL.RawQuery = q.Encode()
				c.Request.RequestURI = c.Request.URL.RequestURI()
			}
		}
		c.Next()
	}
}
