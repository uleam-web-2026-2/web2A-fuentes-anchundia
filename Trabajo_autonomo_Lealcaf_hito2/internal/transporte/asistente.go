// Package transporte contiene las nuevas puertas HTTP sin acceso directo a la base.
package transporte

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"sync"
	"time"

	"fidelizacion/internal/asistente"
	"fidelizacion/internal/fidelizacion"
	"github.com/gin-gonic/gin"
)

type NegocioAsistente interface {
	PuntosPara(fidelizacion.Quien) (fidelizacion.ConsultaPuntos, error)
	ListarRecompensas() ([]fidelizacion.Recompensa, error)
}

type Asistente struct {
	Ayudante *asistente.Asistente
	Negocio  NegocioAsistente
	Limite   int
	mu       sync.Mutex
	ventanas map[uint]ventana
}

type ventana struct {
	Inicio   time.Time
	Cantidad int
}

func LimiteIA(leer func(string) string) (int, error) {
	v := leer("LIMITE_IA_POR_HORA")
	if v == "" {
		return 10, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 1 || n > 20 {
		return 0, errors.New("LIMITE_IA_POR_HORA debe estar entre 1 y 20")
	}
	return n, nil
}

// Registrar debe llamarse explícitamente al integrar: no altera las rutas originales.
func (a *Asistente) Registrar(r *gin.Engine, auth *fidelizacion.Autenticacion) error {
	if a.Limite < 1 || a.Limite > 20 || a.Ayudante == nil || a.Negocio == nil {
		return errors.New("configuración inválida del asistente")
	}
	r.POST("/recompensas/recomendar", auth.Middleware(), fidelizacion.SoloRol(fidelizacion.RolCliente), a.recomendar)
	return nil
}

func (a *Asistente) aceptar(id uint, ahora time.Time) (bool, int) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.ventanas == nil {
		a.ventanas = make(map[uint]ventana)
	}
	for key, v := range a.ventanas {
		if !ahora.Before(v.Inicio.Add(time.Hour)) {
			delete(a.ventanas, key)
		}
	}
	v := a.ventanas[id]
	if v.Inicio.IsZero() {
		v.Inicio = ahora
	}
	if v.Cantidad >= a.Limite {
		return false, max(1, int(time.Until(v.Inicio.Add(time.Hour)).Seconds()))
	}
	v.Cantidad++
	a.ventanas[id] = v
	return true, 0
}

func (a *Asistente) recomendar(c *gin.Context) {
	if ok, reintento := a.aceptar(c.GetUint("cuenta_id"), time.Now()); !ok {
		c.Header("Retry-After", strconv.Itoa(reintento))
		c.JSON(http.StatusTooManyRequests, gin.H{"error": "Usaste el asistente muchas veces en la última hora. Puedes consultar el catálogo."})
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4096)
	var entrada struct {
		Texto string `json:"texto"`
	}
	if c.ShouldBindJSON(&entrada) != nil {
		c.JSON(400, gin.H{"error": "Envía tu preferencia en formato JSON."})
		return
	}
	inicio := time.Now()
	resultado := "error"
	defer func() {
		slog.Info("ia", "usuario", c.GetUint("cuenta_id"), "ms", time.Since(inicio).Milliseconds(), "resultado", resultado)
	}()
	puntos, err := a.Negocio.PuntosPara(fidelizacion.Quien{ClienteID: c.GetUint("cliente_id")})
	if err != nil {
		c.JSON(503, gin.H{"error": "No pudimos consultar tus puntos. Inténtalo de nuevo."})
		return
	}
	catalogo, err := a.Negocio.ListarRecompensas()
	if err != nil {
		c.JSON(503, gin.H{"error": "No pudimos consultar las recompensas. Inténtalo de nuevo."})
		return
	}
	lista := make([]asistente.Recompensa, 0, len(catalogo))
	for _, r := range catalogo {
		if r.Activa {
			lista = append(lista, asistente.Recompensa{ID: r.ID, Nombre: r.Nombre, Puntos: r.PuntosNecesarios})
		}
	}
	sugerencia, err := a.Ayudante.Recomendar(c.Request.Context(), entrada.Texto, puntos.Saldo, lista)
	switch {
	case err == nil:
		resultado = "ok"
		c.JSON(200, sugerencia)
	case errors.Is(err, asistente.ErrNoDisponible):
		c.JSON(503, gin.H{"error": "El asistente no está disponible en este momento. Puedes consultar el catálogo."})
	case errors.Is(err, asistente.ErrFraseInvalida), errors.Is(err, asistente.ErrNoEntendio):
		c.JSON(422, gin.H{"error": "Escribe una preferencia de hasta 300 caracteres, por ejemplo: quiero una recompensa de café."})
	default:
		c.JSON(503, gin.H{"error": "No pudimos preparar la recomendación. Inténtalo de nuevo."})
	}
}
