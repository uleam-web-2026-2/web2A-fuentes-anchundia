package fidelizacion

import "context"

// Quien expresa los permisos del actor en el negocio, sin conocer JWT ni HTTP.
// Guía 3, paso 1.1. Son métodos nuevos; los métodos originales se conservan.
type Quien struct {
	ClienteID  uint
	Administra bool
}

type CanjePropio struct {
	Canje
	RecompensaNombre string
}

func (s *Servicio) ListarCanjesPropios(ctx context.Context, q Quien) ([]CanjePropio, error) {
	if q.Administra || q.ClienteID == 0 {
		return nil, ErrProhibido
	}
	return s.Repo.CanjesDeCliente(ctx, q.ClienteID)
}

func (s *Servicio) PuntosPara(q Quien) (ConsultaPuntos, error) {
	if q.ClienteID == 0 {
		return ConsultaPuntos{}, ErrProhibido
	}
	return s.ConsultarPuntos(q.ClienteID, RolCliente, q.ClienteID)
}

func (s *Servicio) VerCanjePara(q Quien, id uint) (Canje, error) {
	if q.Administra {
		return s.ObtenerCanje(id, RolAdministrador, 0)
	}
	if q.ClienteID == 0 {
		return Canje{}, ErrProhibido
	}
	return s.ObtenerCanje(id, RolCliente, q.ClienteID)
}

func (s *Servicio) SolicitarCanjePor(q Quien, entrada EntradaCanje) (Canje, error) {
	if q.Administra || q.ClienteID == 0 {
		return Canje{}, ErrProhibido
	}
	return s.SolicitarCanje(q.ClienteID, entrada)
}

func (s *Servicio) CambiarEstadoCanjePor(q Quien, id uint, estado string) (Canje, error) {
	if !q.Administra {
		return Canje{}, ErrProhibido
	}
	return s.ActualizarEstadoCanje(id, estado)
}
