package fidelizacion

// ConsultarClientePara y ConsultarSucursal completan las consultas marcadas plan
// en el contrato recibido, sin modificar entidades ni repositorios existentes.
func (s *Servicio) ConsultarClientePara(q Quien, id uint) (Cliente, error) {
	if id == 0 {
		return Cliente{}, ErrDatosInvalidos
	}
	if !q.Administra && (q.ClienteID == 0 || q.ClienteID != id) {
		return Cliente{}, ErrProhibido
	}
	return s.Repo.Cliente(id, false)
}
func (s *Servicio) ConsultarSucursal(id uint) (Sucursal, error) {
	if id == 0 {
		return Sucursal{}, ErrDatosInvalidos
	}
	return s.Repo.Sucursal(id)
}
