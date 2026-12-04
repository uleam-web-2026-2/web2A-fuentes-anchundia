package transporte

import (
	"fidelizacion/internal/fidelizacion"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-chi/cors"
)

type validadorSesion interface {
	ValidarToken(string) (fidelizacion.Identidad, error)
}

// Autenticar valida el Bearer antes de exponer la identidad a los manejadores.
func Autenticar(tokens validadorSesion) gin.HandlerFunc {
	return func(c *gin.Context) {
		partes := strings.Fields(c.GetHeader("Authorization"))
		if len(partes) != 2 || !strings.EqualFold(partes[0], "Bearer") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "se requiere un token Bearer"})
			return
		}
		identidad, err := tokens.ValidarToken(partes[1])
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": fidelizacion.ErrTokenInvalido.Error()})
			return
		}
		c.Set("cuenta_id", identidad.CuentaID)
		c.Set("rol", identidad.Rol)
		c.Set("cliente_id", identidad.ClienteID)
		c.Next()
	}
}

// CORS adapta el middleware net/http del kit a la cadena de Gin.
func CORS() gin.HandlerFunc {
	middleware := cors.Handler(cors.Options{
		AllowedOrigins: fidelizacion.OrigenesFront(),
		AllowedMethods: []string{"GET", "POST", "PATCH"},
		AllowedHeaders: []string{"Authorization", "Content-Type"},
		MaxAge:         300,
	})
	return func(c *gin.Context) {
		middleware(http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {
			c.Next()
		})).ServeHTTP(c.Writer, c.Request)
		// Si CORS atendió OPTIONS, Gin no debe ejecutar más manejadores.
		c.Abort()
	}
}

func ConfigurarRegistroJSON() { slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil))) }
func RegistroGinJSON() gin.HandlerFunc {
	return func(c *gin.Context) {
		inicio := time.Now()
		c.Next()
		slog.Info("http", "usuario", c.GetUint("cuenta_id"), "metodo", c.Request.Method, "ruta", c.Request.URL.Path, "ms", time.Since(inicio).Milliseconds(), "resultado", c.Writer.Status())
	}
}

// OcultarTokenMCP debe ir antes del Logger en el arranque autorizado.
// El token se traduce a Bearer y se quita de la dirección antes de registrarla.
func OcultarTokenMCP() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.URL.Path == "/mcp" {
			q := c.Request.URL.Query()
			if q.Has("token") {
				if token := q.Get("token"); token != "" && c.Request.Header.Get("Authorization") == "" {
					c.Request.Header.Set("Authorization", "Bearer "+token)
				}
				q.Del("token")
				c.Request.URL.RawQuery = q.Encode()
				c.Request.RequestURI = c.Request.URL.RequestURI()
			}
		}
		c.Next()
	}
}

func ipDeUsuario(r *http.Request) (string, error) {
	return fidelizacion.ResolverIPDeUsuario(r.RemoteAddr, r.Header.Get("CF-Connecting-IP"))
}

func LimitarCuerpo(maximo int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maximo)
		c.Next()
	}
}
