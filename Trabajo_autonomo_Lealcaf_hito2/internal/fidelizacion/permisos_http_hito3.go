package fidelizacion

import "context"

func (s *Servicio) RegistrarCompraPor(q Quien, entrada EntradaCompra) (ResultadoCompra, error) {
	if !q.Administra {
		return ResultadoCompra{}, ErrProhibido
	}
	return s.RegistrarCompra(entrada)
}
func (s *Servicio) ListarCanjesPara(q Quien, estado string) ([]Canje, error) {
	if !q.Administra {
		return nil, ErrProhibido
	}
	return s.ListarCanjes(estado)
}
func (s *Servicio) ListarSolicitudesPagoPara(q Quien, ctx context.Context) ([]SolicitudPago, error) {
	if !q.Administra {
		return nil, ErrProhibido
	}
	return s.ListarSolicitudesPago(ctx)
}
