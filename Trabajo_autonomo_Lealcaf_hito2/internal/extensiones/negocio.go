package extensiones

import (
	"fidelizacion/internal/fidelizacion"
	"fidelizacion/internal/transporte"
	"github.com/gin-gonic/gin"
	"time"
)

// ConectarNegocio conserva el mismo servicio, repositorio y hub del código
// recibido. Solo los adaptadores HTTP activos pasan al paquete transporte.
func ConectarNegocio(r *gin.Engine, repo fidelizacion.Repositorio, auth *fidelizacion.Autenticacion, ttl time.Duration) *fidelizacion.Servicio {
	avisos := fidelizacion.NuevosAvisos(auth)
	s := &fidelizacion.Servicio{Repo: repo}
	s.AvisarCon(avisos)
	s.AvisarNuevosCon(avisos)
	transporte.RegistrarREST(r, s, auth, avisos, ttl)
	return s
}
