package transporte

import (
	"errors"
	"fidelizacion/internal/embudo"
	"fidelizacion/internal/fidelizacion"
	"github.com/gin-gonic/gin"
	"net/http"
	"sync"
	"time"
)

func RegistrarEmbudo(r *gin.Engine, s embudo.Servicio, auth *fidelizacion.Autenticacion) {
	// Ventana corta, sin persistir direcciones IP ni enviarlas a analítica.
	var mu sync.Mutex
	visitas := map[string]ventana{}
	r.POST("/embudo/visitas", func(c *gin.Context) {
		host, err := fidelizacion.IPDeUsuario(c.Request)
		if err != nil {
			c.AbortWithStatus(400)
			return
		}
		ahora := time.Now()
		mu.Lock()
		for k, v := range visitas {
			if ahora.Sub(v.Inicio) >= time.Minute {
				delete(visitas, k)
			}
		}
		v := visitas[host]
		if v.Inicio.IsZero() {
			v.Inicio = ahora
		}
		v.Cantidad++
		visitas[host] = v
		mu.Unlock()
		if v.Cantidad > 20 {
			c.Header("Retry-After", "60")
			c.JSON(429, gin.H{"error": "Inténtalo de nuevo en un minuto."})
			return
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1024)
		var in struct {
			Origen string `json:"origen"`
		}
		if c.ShouldBindJSON(&in) != nil {
			c.JSON(400, gin.H{"error": "Origen inválido."})
			return
		}
		id, err := s.Llegada(c.Request.Context(), in.Origen)
		if errors.Is(err, embudo.ErrDatos) {
			c.JSON(422, gin.H{"error": "Origen inválido."})
			return
		}
		if err != nil {
			c.JSON(503, gin.H{"error": "No pudimos registrar la llegada."})
			return
		}
		c.JSON(201, gin.H{"visita_id": id})
	})
	r.POST("/embudo/asociar", auth.Middleware(), fidelizacion.SoloRol(fidelizacion.RolCliente), func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1024)
		var in struct {
			ID string `json:"visita_id"`
		}
		if c.ShouldBindJSON(&in) != nil {
			c.JSON(400, gin.H{"error": "Visita inválida."})
			return
		}
		err := s.Asociar(c.Request.Context(), in.ID, c.GetUint("cliente_id"))
		if err != nil {
			codigo := 503
			if errors.Is(err, embudo.ErrConflicto) {
				codigo = 409
			}
			if errors.Is(err, embudo.ErrDatos) {
				codigo = 422
			}
			c.JSON(codigo, gin.H{"error": "No pudimos asociar la visita a esta cuenta."})
			return
		}
		c.Status(204)
	})
}
