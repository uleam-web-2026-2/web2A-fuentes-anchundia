package main

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type repositorioCobros interface {
	guardarUnaVez(context.Context, resultado) (resultado, error)
}

type procesador struct {
	cola   *pgxpool.Pool
	cobros repositorioCobros
	log    *slog.Logger
}

func (p procesador) procesarSiguiente(ctx context.Context) (bool, error) {
	tx, err := p.cola.Begin(ctx)
	if err != nil {
		return false, errors.New("no se pudo abrir una transacción de cola")
	}
	defer func() {
		cierre, cancelar := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
		defer cancelar()
		_ = tx.Rollback(cierre)
	}()

	const tomar = `
		SELECT id, datos FROM public.eventos_pago
		WHERE tipo = $1 AND procesado_en IS NULL
		ORDER BY creado_en, id LIMIT 1 FOR UPDATE SKIP LOCKED`
	var id string
	var datos []byte
	err = tx.QueryRow(ctx, tomar, tipoSolicitado).Scan(&id, &datos)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, errors.New("no se pudo leer la cola")
	}

	var evento solicitud
	err = json.Unmarshal(datos, &evento)
	res, errSimulacion := simularCobro(evento, time.Now())
	invalido := err != nil || evento.EventoID != id || errSimulacion != nil
	if !invalido {
		// El cobro se guarda primero en la base independiente. Si la transacción
		// de cola no confirma, el próximo intento obtiene exactamente ese resultado.
		res, err = p.cobros.guardarUnaVez(ctx, res)
		if err != nil {
			return false, err
		}
		if err := publicarResultado(ctx, tx, res); err != nil {
			return false, err
		}
	}

	const confirmar = "UPDATE public.eventos_pago SET procesado_en = CURRENT_TIMESTAMP WHERE id = $1"
	tag, err := tx.Exec(ctx, confirmar, id)
	if err != nil || tag.RowsAffected() != 1 {
		return false, errors.New("no se pudo confirmar el mensaje de cobro")
	}
	if err := tx.Commit(ctx); err != nil {
		return false, errors.New("no se pudo confirmar la transacción de cola")
	}
	if invalido {
		p.log.Warn("mensaje de cobro descartado por formato inválido")
	}
	return true, nil
}

func publicarResultado(ctx context.Context, tx pgx.Tx, res resultado) error {
	datos, err := json.Marshal(res)
	if err != nil {
		return errors.New("no se pudo codificar el resultado de pago")
	}
	const publicar = `
		INSERT INTO public.eventos_pago (id, tipo, datos, creado_en)
		VALUES ($1, $2, $3, $4) ON CONFLICT (id) DO NOTHING`
	if _, err := tx.Exec(ctx, publicar, res.EventoID, res.Tipo, string(datos), res.OcurridoEn); err != nil {
		return errors.New("no se pudo publicar el resultado de pago")
	}
	return nil
}

func (p procesador) ejecutar(ctx context.Context) {
	for ctx.Err() == nil {
		intento, cancelar := context.WithTimeout(ctx, 5*time.Second)
		procesado, err := p.procesarSiguiente(intento)
		cancelar()
		if err != nil && ctx.Err() == nil {
			p.log.Warn("se reintentará el procesamiento de pagos", "error", err.Error())
		}
		if procesado {
			continue
		}
		intervalo := time.NewTimer(time.Second)
		select {
		case <-ctx.Done():
			intervalo.Stop()
		case <-intervalo.C:
		}
	}
}
