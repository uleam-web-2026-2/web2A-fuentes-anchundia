package main

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestPostgresReintentoDevuelveElMismoCobro(t *testing.T) {
	url := os.Getenv("PAGOS_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("define PAGOS_TEST_DATABASE_URL para probar PostgreSQL")
	}
	ctx, cancelar := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelar()
	config, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal("configuración inválida de PostgreSQL para pruebas")
	}
	config.MaxConns = 1
	config.AfterConnect = func(ctx context.Context, conexion *pgx.Conn) error {
		// La tabla vive solo en la conexión de prueba. PostgreSQL la descarta al cerrarla.
		ddl := strings.Replace(esquemaCobros, "CREATE TABLE", "CREATE TEMP TABLE", 1)
		_, err := conexion.Exec(ctx, ddl)
		return err
	}
	db, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatal("no se pudo abrir PostgreSQL para pruebas")
	}
	defer db.Close()

	cobros := cobrosPostgres{base: db}
	entrada := solicitudEjemplo()
	entrada.Cupon = "BIENVENIDA10"
	aprobado, err := simularCobro(entrada, entrada.OcurridoEn.Add(time.Second))
	if err != nil {
		t.Fatal(err)
	}
	primero, err := cobros.guardarUnaVez(ctx, aprobado)
	if err != nil {
		t.Fatal(err)
	}

	entrada.EventoID = "E-2"
	entrada.Cupon = ""
	entrada.MedioPrueba = "rechazo"
	reintento, err := simularCobro(entrada, entrada.OcurridoEn.Add(5*time.Second))
	if err != nil {
		t.Fatal(err)
	}
	segundo, err := cobros.guardarUnaVez(ctx, reintento)
	if err != nil {
		t.Fatal(err)
	}
	if primero != segundo || segundo.Tipo != tipoAprobado || segundo.MontoCentavos != 450 {
		t.Fatalf("el reintento cambió el primer cobro: primero=%+v segundo=%+v", primero, segundo)
	}
	var filas int
	if err := db.QueryRow(ctx, "SELECT count(*) FROM cobros").Scan(&filas); err != nil || filas != 1 {
		t.Fatalf("se esperaba un solo cobro, filas=%d", filas)
	}
}
