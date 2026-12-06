package almacen

import (
	"context"
	"database/sql"
	"fidelizacion/internal/reportes"
	"time"
)

type Reportes struct{ DB *sql.DB }

func (a Reportes) Ventas(ctx context.Context, desde, hasta time.Time, estado string) ([]reportes.Venta, error) {
	// El total por fecha y estado se conserva. El desglose identifica el método
	// de cada compra, incluso las del mostrador que no tienen solicitud de pago.
	// Las bases anteriores a los pagos manuales pueden carecer de estos campos.
	// Extraerlos de la fila como JSON devuelve NULL cuando la columna no existe.
	const consulta = `WITH operaciones AS (
	 SELECT c.fecha, 'pagada'::text AS estado, round(c.total::numeric * 100)::bigint AS centavos,
	  COALESCE(to_jsonb(p)->>'metodo', 'mostrador') AS metodo
	 FROM compras c LEFT JOIN solicitudes_pago p
	  ON (to_jsonb(p)->>'compra_id')::bigint = c.id AND p.estado = 'pagada'
	 WHERE c.fecha >= $1 AND c.fecha < $2
	 UNION ALL
	 SELECT fecha, CASE WHEN estado = 'pendiente' AND
	  fecha + CASE to_jsonb(p)->>'metodo' WHEN 'efectivo' THEN interval '2 hours' WHEN 'deuna' THEN interval '24 hours' END <= CURRENT_TIMESTAMP
	  THEN 'vencida' ELSE estado END, 0::bigint, COALESCE(to_jsonb(p)->>'metodo', 'tarjeta')
	 FROM solicitudes_pago p
	 WHERE fecha >= $1 AND fecha < $2 AND estado <> 'pagada'
	) SELECT to_char(fecha AT TIME ZONE 'America/Guayaquil','YYYY-MM-DD'), estado, metodo,
	 count(*), sum(centavos) FROM operaciones WHERE ($3 = '' OR estado = $3)
	 GROUP BY 1,2,3 ORDER BY 1,2,3`
	filas, err := a.DB.QueryContext(ctx, consulta, desde, hasta, estado)
	if err != nil {
		return nil, err
	}
	defer filas.Close()
	resultado := []reportes.Venta{}
	for filas.Next() {
		var fecha, estado string
		var medio reportes.VentaPorMedio
		if err := filas.Scan(&fecha, &estado, &medio.Metodo, &medio.Cantidad, &medio.TotalCentavos); err != nil {
			return nil, err
		}
		n := len(resultado)
		if n == 0 || resultado[n-1].Fecha != fecha || resultado[n-1].Estado != estado {
			resultado = append(resultado, reportes.Venta{Fecha: fecha, Estado: estado})
		}
		venta := &resultado[len(resultado)-1]
		venta.Cantidad += medio.Cantidad
		venta.TotalCentavos += medio.TotalCentavos
		venta.PorMedio = append(venta.PorMedio, medio)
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
