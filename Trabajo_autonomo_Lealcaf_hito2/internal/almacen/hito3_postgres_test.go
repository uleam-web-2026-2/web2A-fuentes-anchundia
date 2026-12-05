package almacen

import (
	"context"
	"database/sql"
	"os"
	"testing"
	"time"

	"fidelizacion/internal/embudo"
	"fidelizacion/internal/reportes"
	_ "github.com/jackc/pgx/v5/stdlib"
)

// Esta base debe ser exclusiva y vacía. No se usan bases del proyecto ni datos
// reales. El ejecutor de auditoría crea hito3_extensiones en su contenedor propio.
func TestHito3PostgresReportesYEmbudo(t *testing.T) {
	url := os.Getenv("HITO3_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("configure HITO3_TEST_DATABASE_URL con hito3_extensiones vacía")
	}
	db, err := sql.Open("pgx", url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	ctx, cancelar := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancelar()
	var nombre string
	if err := db.QueryRowContext(ctx, "SELECT current_database()").Scan(&nombre); err != nil || nombre != "hito3_extensiones" {
		t.Fatal("se requiere la base exclusiva hito3_extensiones")
	}
	const fixture = `CREATE TABLE clientes(id bigint PRIMARY KEY, origen_registro text,fecha_registro timestamptz NOT NULL);
	 CREATE TABLE solicitudes_pago(pago_id varchar(64) PRIMARY KEY,cliente_id bigint REFERENCES clientes(id),estado text,cupon text,monto_pagado_centavos bigint,fecha timestamptz);
	 CREATE TABLE compras(id bigint PRIMARY KEY,total numeric,fecha timestamptz);
	 CREATE TABLE recompensas(id bigint PRIMARY KEY,nombre text);
	 CREATE TABLE canjes(id bigint PRIMARY KEY,recompensa_id bigint,estado text,fecha timestamptz);`
	if _, err := db.ExecContext(ctx, fixture); err != nil {
		t.Fatal("base no vacía o error en fixture:", err)
	}
	t.Cleanup(func() {
		// Solo se eliminan las tablas que esta prueba creó en su base exclusiva.
		_, err := db.Exec("DROP TABLE IF EXISTS eventos_conversion,solicitudes_pago,compras,canjes,recompensas,clientes,hito3_migraciones; DROP FUNCTION IF EXISTS registrar_conversion_lealcafe()")
		if err != nil {
			t.Error("limpieza de fixtures:", err)
		}
	})
	migracion, err := os.ReadFile("../../db/hito3/001_embudo.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, string(migracion)); err != nil {
		t.Fatal("migración nueva:", err)
	}
	s := embudo.Servicio{Repo: Embudo{DB: db}}
	for _, c := range []struct {
		id            int
		estado, cupon string
	}{{1, "pagada", "BIENVENIDA10"}, {2, "rechazada", "BIENVENIDA10"}, {3, "pagada", ""}} {
		visita, err := s.Llegada(ctx, "instagram")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.ExecContext(ctx, "INSERT INTO clientes VALUES($1,'instagram',clock_timestamp())", c.id); err != nil {
			t.Fatal(err)
		}
		if err := s.Asociar(ctx, visita, uint(c.id)); err != nil {
			t.Fatal(err)
		}
		if _, err := db.ExecContext(ctx, "INSERT INTO solicitudes_pago VALUES($1,$2,'pendiente',$3,NULL,clock_timestamp())", string(rune('A'+c.id)), c.id, c.cupon); err != nil {
			t.Fatal(err)
		}
		for range 2 {
			if _, err := db.ExecContext(ctx, "UPDATE solicitudes_pago SET estado=$1,monto_pagado_centavos=450 WHERE cliente_id=$2", c.estado, c.id); err != nil {
				t.Fatal(err)
			}
		}
	}
	var conversiones int
	if err := db.QueryRowContext(ctx, "SELECT count(*) FROM eventos_conversion WHERE operacion_en IS NOT NULL").Scan(&conversiones); err != nil || conversiones != 1 {
		t.Fatalf("conversiones=%d error=%v", conversiones, err)
	}
	conteos, err := (Embudo{DB: db}).Contar(ctx, time.Now().Add(-time.Hour), time.Now().Add(time.Hour))
	if err != nil || len(conteos) != 1 || conteos[0].Llegaron != 3 || conteos[0].Registraron != 3 || conteos[0].Convirtieron != 1 {
		t.Fatalf("conteos=%+v error=%v", conteos, err)
	}
	const datos = `INSERT INTO compras VALUES(1,4.50,'2026-12-01T15:00:00Z');
	 INSERT INTO solicitudes_pago VALUES('pendiente-reporte',1,'pendiente','',NULL,'2026-12-01T16:00:00Z');
	 INSERT INTO recompensas VALUES(1,'Café');
	 INSERT INTO canjes VALUES(1,1,'confirmado','2026-12-01T16:00:00Z'),(2,1,'cancelado','2026-12-01T17:00:00Z');`
	if _, err := db.ExecContext(ctx, datos); err != nil {
		t.Fatal(err)
	}
	reportesServicio := reportes.Servicio{Repo: Reportes{DB: db}}
	ventas, err := reportesServicio.Ventas(ctx, true, reportes.Filtro{Desde: "2026-12-01", Hasta: "2026-12-01"})
	if err != nil || len(ventas) != 2 {
		t.Fatalf("ventas=%+v error=%v", ventas, err)
	}
	for _, v := range ventas {
		if v.Estado == "pagada" && (v.Cantidad != 1 || v.TotalCentavos != 450) {
			t.Fatalf("aprobadas duplicadas: %+v", v)
		}
	}
	premios, err := reportesServicio.Recompensas(ctx, true, reportes.Filtro{Desde: "2026-12-01", Hasta: "2026-12-01"})
	if err != nil || len(premios) != 1 || premios[0].Cantidad != 1 {
		t.Fatalf("premios=%+v error=%v", premios, err)
	}
}
