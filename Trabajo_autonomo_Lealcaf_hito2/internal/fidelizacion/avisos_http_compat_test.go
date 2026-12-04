package fidelizacion

import (
	"context"
	"net/http"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/gin-gonic/gin"
)

// Conectar valida la sesión antes de Accept, fuera del guardia Bearer.
func (a *Avisos) Conectar(c *gin.Context) {
	token := c.GetString("token_ws")
	if token == "" {
		token = c.Query("token")
	}
	id, err := a.auth.ValidarToken(token)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "sin sesión: token ausente, inválido o vencido"})
		return
	}
	conn, err := websocket.Accept(c.Writer, c.Request, &websocket.AcceptOptions{OriginPatterns: origenesFront()})
	if err != nil {
		return
	}
	defer conn.CloseNow()
	canal := a.suscribir(id)
	defer a.quitar(id, canal)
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

// OcultarTokenWS evita que Gin escriba una credencial en el log desde el origen.
// El JWT original solo vive en el contexto de esta petición.
func OcultarTokenWS() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.URL.Path == "/ws" {
			q := c.Request.URL.Query()
			if token := q.Get("token"); token != "" {
				c.Set("token_ws", token)
				q.Set("token", "BORRADO")
				c.Request.URL.RawQuery = q.Encode()
			}
		}
		c.Next()
	}
}
