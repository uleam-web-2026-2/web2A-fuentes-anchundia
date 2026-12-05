package almacen

import (
	"context"
	"database/sql"
	"fidelizacion/internal/embudo"
	"time"
)

type Embudo struct{ DB *sql.DB }

func (a Embudo) Crear(ctx context.Context, id, origen string) error {
	_, err := a.DB.ExecContext(ctx, "INSERT INTO eventos_conversion(visita_id,origen) VALUES ($1,$2)", id, origen)
	return err
}
func (a Embudo) Asociar(ctx context.Context, id string, clienteID uint) error {
	// Solo se vincula a una cuenta creada después de la llegada y con el mismo
	// origen guardado por registro. El usuario sale del JWT, no del JSON.
	const consulta = `UPDATE eventos_conversion e SET cliente_id=c.id,registro_en=c.fecha_registro
	 FROM clientes c WHERE e.visita_id=$1 AND c.id=$2 AND c.origen_registro=e.origen
	 AND c.fecha_registro >= e.llegada_en AND (e.cliente_id IS NULL OR e.cliente_id=c.id)
	 AND NOT EXISTS(SELECT 1 FROM eventos_conversion otra WHERE otra.cliente_id=c.id AND otra.visita_id<>e.visita_id)`
	r, err := a.DB.ExecContext(ctx, consulta, id, clienteID)
	if err != nil {
		return err
	}
	n, err := r.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return embudo.ErrConflicto
	}
	return nil
}
func (a Embudo) Contar(ctx context.Context, desde, hasta time.Time) ([]embudo.Conteo, error) {
	const consulta = `SELECT origen,count(*),count(*) FILTER(WHERE registro_en >= $1 AND registro_en < $2),
	 count(*) FILTER(WHERE operacion_en >= $1 AND operacion_en < $2)
	 FROM eventos_conversion WHERE llegada_en >= $1 AND llegada_en < $2 AND origen <> 'prueba'
	 GROUP BY origen ORDER BY origen`
	filas, err := a.DB.QueryContext(ctx, consulta, desde, hasta)
	if err != nil {
		return nil, err
	}
	defer filas.Close()
	salida := []embudo.Conteo{}
	for filas.Next() {
		var c embudo.Conteo
		if err := filas.Scan(&c.Origen, &c.Llegaron, &c.Registraron, &c.Convirtieron); err != nil {
			return nil, err
		}
		salida = append(salida, c)
	}
	return salida, filas.Err()
}
