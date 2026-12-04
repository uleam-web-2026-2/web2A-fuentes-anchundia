// Package extensiones conecta piezas nuevas sin reemplazar el arranque original.
package extensiones

import (
	"database/sql"
	"fidelizacion/internal/almacen"
	"fidelizacion/internal/asistente"
	"fidelizacion/internal/embudo"
	"fidelizacion/internal/fidelizacion"
	"fidelizacion/internal/herramientas"
	"fidelizacion/internal/modelos"
	"fidelizacion/internal/reportes"
	"fidelizacion/internal/transporte"
	"github.com/gin-gonic/gin"
	"log/slog"
	"os"
	"time"
)

func Registrar(r *gin.Engine, db *sql.DB, servicio *fidelizacion.Servicio, auth *fidelizacion.Autenticacion) error {
	if err := fidelizacion.ValidarConfiguracionPublicacion(); err != nil {
		return err
	}
	modelo, err := modelos.Elegir(os.Getenv)
	if err != nil {
		return err
	}
	limite, err := transporte.LimiteIA(os.Getenv)
	if err != nil {
		return err
	}
	gql, err := transporte.NuevoGraphQL(reportes.Servicio{Repo: almacen.Reportes{DB: db}})
	if err != nil {
		return err
	}
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	if err := (&transporte.Asistente{Ayudante: asistente.Nuevo(modelo, 4*time.Second), Negocio: servicio, Limite: limite}).Registrar(r, auth); err != nil {
		return err
	}
	r.POST("/graphql", transporte.Autenticar(auth), transporte.SoloRol(fidelizacion.RolAdministrador), gql)
	r.Any("/mcp", gin.WrapH(herramientas.Manejador(herramientas.Nuevo(servicio), auth)))
	transporte.RegistrarEmbudo(r, embudo.Servicio{Repo: almacen.Embudo{DB: db}}, auth)
	transporte.RegistrarConsultas(r, servicio, auth)
	return nil
}
