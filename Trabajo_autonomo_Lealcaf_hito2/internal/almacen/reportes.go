package almacen

import (
	"context"
	"database/sql"
	"fidelizacion/internal/reportes"
	"time"
)

type Reportes struct{ DB *sql.DB }

func (a Reportes) Ventas(ctx context.Context, desde, hasta time.Time, estado string) ([]reportes.Venta, error) {
	// Las compras incluyen mostrador y pagos aprobados. Solo añadimos solicitudes
	// pendientes/rechazadas: una compra aprobada nunca se cuenta dos veces.
	const consulta = `WITH operaciones AS (
	 SELECT fecha, 'pagada'::text AS estado, round(total::numeric * 100)::bigint AS centavos FROM compras
	 WHERE fecha >= $1 AND fecha < $2
	 UNION ALL
	 SELECT fecha, estado, 0::bigint FROM solicitudes_pago
	 WHERE fecha >= $1 AND fecha < $2 AND estado <> 'pagada'
	) SELECT to_char(fecha AT TIME ZONE 'America/Guayaquil','YYYY-MM-DD'), estado,
	 count(*), sum(centavos) FROM operaciones WHERE ($3 = '' OR estado = $3)
	 GROUP BY 1,2 ORDER BY 1,2`
	filas, err := a.DB.QueryContext(ctx, consulta, desde, hasta, estado)
	if err != nil {
		return nil, err
	}
	defer filas.Close()
	resultado := []reportes.Venta{}
	for filas.Next() {
		var v reportes.Venta
		if err := filas.Scan(&v.Fecha, &v.Estado, &v.Cantidad, &v.TotalCentavos); err != nil {
			return nil, err
		}
		resultado = append(resultado, v)
	}
	return resultado, filas.Err()
}
func (a Reportes) Recompensas(ctx context.Context, desde, hasta time.Time) ([]reportes.Recompensa, error) {
	const consulta = `SELECT r.id::text,r.nombre,count(*) FROM canjes c
	 JOIN recompensas r ON r.id=c.recompensa_id
	 WHERE c.fecha >= $1 AND c.fecha < $2 AND c.estado='confirmado'
	 GROUP BY r.id,r.nombre ORDER BY count(*) DESC,r.id LIMIT 20`
	filas, err := a.DB.QueryContext(ctx, consulta, desde, hasta)
	if err != nil {
		return nil, err
	}
	defer filas.Close()
	resultado := []reportes.Recompensa{}
	for filas.Next() {
		var v reportes.Recompensa
		if err := filas.Scan(&v.ID, &v.Nombre, &v.Cantidad); err != nil {
			return nil, err
		}
		resultado = append(resultado, v)
	}
	return resultado, filas.Err()
}
