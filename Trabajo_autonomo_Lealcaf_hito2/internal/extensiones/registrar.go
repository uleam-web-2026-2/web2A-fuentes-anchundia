// Package extensiones conecta piezas nuevas sin reemplazar el arranque original.
package extensiones

import (
	"database/sql"
	"fidelizacion/internal/almacen"
	"fidelizacion/internal/fidelizacion"
	"fidelizacion/internal/reportes"
	"fidelizacion/internal/transporte"
	"github.com/gin-gonic/gin"
	"log/slog"
	"os"
)

func Registrar(r *gin.Engine, db *sql.DB, servicio *fidelizacion.Servicio, auth *fidelizacion.Autenticacion) error {
	if err := fidelizacion.ValidarConfiguracionPublicacion(); err != nil {
		return err
	}
	gql, err := transporte.NuevoGraphQL(reportes.Servicio{Repo: almacen.Reportes{DB: db}})
	if err != nil {
		return err
	}
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	r.POST("/graphql", auth.Middleware(), fidelizacion.SoloRol(fidelizacion.RolAdministrador), gql)
	transporte.RegistrarConsultas(r, servicio, auth)
	return nil
}
