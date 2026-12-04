package transporte

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestTokenQuedaFueraDeLaDireccionRegistrada(t *testing.T) {
	const token = "credencial-ficticia-de-verificacion"
	router := gin.New()
	router.Use(OcultarTokenMCP(), OcultarTokenWS())
	router.GET("/mcp", func(c *gin.Context) {
		if c.Request.Header.Get("Authorization") != "Bearer "+token {
			t.Error("MCP no recibió la identidad que necesita su guardia")
		}
		c.Status(http.StatusNoContent)
	})
	router.GET("/ws", func(c *gin.Context) {
		if c.GetString("token_ws") != token {
			t.Error("WebSocket no recibió la identidad en el contexto")
		}
		c.Status(http.StatusNoContent)
	})
	for _, ruta := range []string{"/mcp", "/ws"} {
		req := httptest.NewRequest(http.MethodGet, ruta+"?token="+token+"&origen=demo", nil)
		router.ServeHTTP(httptest.NewRecorder(), req)
		if strings.Contains(req.RequestURI, token) || strings.Contains(req.URL.RawQuery, token) {
			t.Errorf("%s conservó el token en la dirección de la petición", ruta)
		}
		if req.URL.Query().Get("origen") != "demo" {
			t.Errorf("%s perdió un parámetro ajeno al token", ruta)
		}
	}
}
