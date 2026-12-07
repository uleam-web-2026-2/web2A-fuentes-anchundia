package transporte

import (
	"errors"
	"fidelizacion/internal/fidelizacion"
	"github.com/gin-gonic/gin"
	"strconv"
)

func RegistrarConsultas(r *gin.Engine, s *fidelizacion.Servicio, auth *fidelizacion.Autenticacion) {
	g := r.Group("", Autenticar(auth))
	g.GET("/clientes/:id", func(c *gin.Context) {
		id, e := strconv.ParseUint(c.Param("id"), 10, 32)
		if e != nil || id == 0 {
			c.JSON(400, gin.H{"error": "Identificador inválido."})
			return
		}
		q := fidelizacion.Quien{ClienteID: c.GetUint("cliente_id"), Administra: c.GetString("rol") == fidelizacion.RolAdministrador}
		v, e := s.ConsultarClientePara(q, uint(id))
		if e != nil {
			errorConsulta(c, e)
			return
		}
		correo := v.Correo
		if v.OrigenRegistro == "mostrador" {
			correo = ""
		}
		c.JSON(200, gin.H{"id": v.ID, "nombre": v.Nombre, "correo": correo, "telefono": v.Telefono, "fecha_registro": v.FechaRegistro, "activo": v.Activo})
	})
	g.GET("/sucursales/:id", func(c *gin.Context) {
		id, e := strconv.ParseUint(c.Param("id"), 10, 32)
		if e != nil || id == 0 {
			c.JSON(400, gin.H{"error": "Identificador inválido."})
			return
		}
		v, e := s.ConsultarSucursal(uint(id))
		if e != nil {
			errorConsulta(c, e)
			return
		}
		c.JSON(200, v)
	})
}
func errorConsulta(c *gin.Context, err error) {
	codigo := 503
	mensaje := "No pudimos consultar la información. Inténtalo de nuevo."
	switch {
	case errors.Is(err, fidelizacion.ErrProhibido):
		codigo = 403
		mensaje = "No tienes permiso para consultar estos datos."
	case errors.Is(err, fidelizacion.ErrNoEncontrado):
		codigo = 404
		mensaje = "No encontramos ese registro."
	case errors.Is(err, fidelizacion.ErrDatosInvalidos):
		codigo = 422
		mensaje = "Revisa el identificador."
	}
	c.JSON(codigo, gin.H{"error": mensaje})
}
