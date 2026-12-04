package main

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const esquemaCobros = `
CREATE TABLE IF NOT EXISTS cobros (
	pago_id varchar(64) PRIMARY KEY,
	tipo text NOT NULL,
	monto_centavos bigint NOT NULL,
	moneda text NOT NULL CHECK (moneda = 'USD'),
	motivo_codigo text NOT NULL DEFAULT '',
	ocurrido_en timestamptz NOT NULL,
	CHECK ((tipo = 'pago_aprobado' AND monto_centavos > 0 AND motivo_codigo = '')
		OR (tipo = 'pago_rechazado' AND monto_centavos = 0 AND motivo_codigo <> ''))
)`

func abrirBase(ctx context.Context, variable, url string) (*pgxpool.Pool, error) {
	if strings.TrimSpace(url) == "" {
		return nil, errors.New("falta la variable " + variable)
	}
	config, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, errors.New("configuración inválida en " + variable)
	}
	config.ConnConfig.ConnectTimeout = 5 * time.Second
	config.MaxConns = 4

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, errors.New("no se pudo iniciar la conexión de " + variable)
	}
	return pool, nil
}

func migrarCobros(ctx context.Context, base *pgxpool.Pool) error {
	if _, err := base.Exec(ctx, esquemaCobros); err != nil {
		return errors.New("no se pudo preparar la tabla de cobros")
	}
	return nil
}

type cobrosPostgres struct{ base *pgxpool.Pool }

func (c cobrosPostgres) guardarUnaVez(ctx context.Context, propuesto resultado) (resultado, error) {
	const insertar = `
		INSERT INTO cobros (pago_id, tipo, monto_centavos, moneda, motivo_codigo, ocurrido_en)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (pago_id) DO NOTHING
		RETURNING tipo, monto_centavos, moneda, motivo_codigo, ocurrido_en`
	const consultar = `
		SELECT tipo, monto_centavos, moneda, motivo_codigo, ocurrido_en
		FROM cobros WHERE pago_id = $1`

	guardado := resultado{Version: 1, EventoID: prefijoResultado + propuesto.PagoID, PagoID: propuesto.PagoID}
	campos := []any{
		&guardado.Tipo, &guardado.MontoCentavos, &guardado.Moneda,
		&guardado.MotivoCodigo, &guardado.OcurridoEn,
	}
	err := c.base.QueryRow(ctx, insertar, propuesto.PagoID, propuesto.Tipo, propuesto.MontoCentavos,
		propuesto.Moneda, propuesto.MotivoCodigo, propuesto.OcurridoEn).Scan(campos...)
	if errors.Is(err, pgx.ErrNoRows) {
		err = c.base.QueryRow(ctx, consultar, propuesto.PagoID).Scan(campos...)
	}
	if err != nil {
		return resultado{}, errors.New("no se pudo guardar o recuperar el cobro")
	}
	guardado.OcurridoEn = guardado.OcurridoEn.UTC()
	return guardado, nil
}
