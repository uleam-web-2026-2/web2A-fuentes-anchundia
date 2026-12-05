// Frontera HTTP activa del criterio 3.4. Conserva el contrato recibido;
// las reglas y la persistencia continúan en el servicio existente.
package transporte

import "fidelizacion/internal/fidelizacion"

// Los DTO son la frontera HTTP. Solo estos tipos definen los nombres del JSON.
// Ni el id, ni el cliente, ni los puntos, ni el estado del canje vienen del cuerpo.
type CanjePeticion = fidelizacion.CanjePeticion

func entradaCanje(p CanjePeticion) fidelizacion.EntradaCanje {
	return fidelizacion.EntradaCanje{RecompensaID: p.RecompensaID, SucursalID: p.SucursalID}
}

type EstadoCanjePeticion = fidelizacion.EstadoCanjePeticion

type CompraPeticion = fidelizacion.CompraPeticion

func entradaCompra(p CompraPeticion) fidelizacion.EntradaCompra {
	return fidelizacion.EntradaCompra{ClienteID: p.ClienteID, SucursalID: p.SucursalID,
		Total: p.Total, NumeroFactura: p.NumeroFactura}
}

type CanjeRespuesta = fidelizacion.CanjeRespuesta

func nuevaCanjeRespuesta(c fidelizacion.Canje) CanjeRespuesta {
	return CanjeRespuesta{ID: c.ID, SucursalID: c.SucursalID, ClienteID: c.ClienteID,
		RecompensaID: c.RecompensaID, PuntosUtilizados: c.PuntosUtilizados,
		Fecha: c.Fecha, Estado: c.Estado}
}

func nuevasCanjesRespuesta(canjes []fidelizacion.Canje) []CanjeRespuesta {
	respuestas := make([]CanjeRespuesta, len(canjes))
	for i, canje := range canjes {
		respuestas[i] = nuevaCanjeRespuesta(canje)
	}
	return respuestas
}

type RecompensaRespuesta = fidelizacion.RecompensaRespuesta

func nuevasRecompensasRespuesta(recompensas []fidelizacion.Recompensa) []RecompensaRespuesta {
	respuestas := make([]RecompensaRespuesta, len(recompensas))
	for i, r := range recompensas {
		respuestas[i] = RecompensaRespuesta{ID: r.ID, Nombre: r.Nombre,
			Descripcion: r.Descripcion, PuntosNecesarios: r.PuntosNecesarios, Activa: r.Activa}
	}
	return respuestas
}

type CompraRespuesta = fidelizacion.CompraRespuesta

type ResultadoCompraRespuesta = fidelizacion.ResultadoCompraRespuesta

func nuevoResultadoCompraRespuesta(r fidelizacion.ResultadoCompra) ResultadoCompraRespuesta {
	c := r.Compra
	return ResultadoCompraRespuesta{
		Compra: CompraRespuesta{ID: c.ID, SucursalID: c.SucursalID, ClienteID: c.ClienteID,
			Fecha: c.Fecha, Total: c.Total, NumeroFactura: c.NumeroFactura},
		PuntosGenerados: r.PuntosGenerados, FechaVencimiento: r.FechaVencimiento,
	}
}

type MovimientoPuntosRespuesta = fidelizacion.MovimientoPuntosRespuesta

type ConsultaPuntosRespuesta = fidelizacion.ConsultaPuntosRespuesta

func nuevaConsultaPuntosRespuesta(r fidelizacion.ConsultaPuntos) ConsultaPuntosRespuesta {
	movimientos := make([]MovimientoPuntosRespuesta, len(r.Movimientos))
	for i, m := range r.Movimientos {
		movimientos[i] = MovimientoPuntosRespuesta{ID: m.ID, ClienteID: m.ClienteID,
			CompraID: m.CompraID, CanjeID: m.CanjeID, Tipo: m.Tipo, Puntos: m.Puntos,
			Fecha: m.Fecha, FechaVencimiento: m.FechaVencimiento}
	}
	return ConsultaPuntosRespuesta{ClienteID: r.ClienteID, Cedula: r.Cedula,
		Nombre: r.Nombre, Saldo: r.Saldo, Movimientos: movimientos}
}
