package fidelizacion

import (
	"strconv"
	"sync"
)

// Avisos conserva un canal por conexión: varias pestañas no se reemplazan.
type Avisos struct {
	auth    *Autenticacion
	mu      sync.Mutex
	canales map[string]map[chan Aviso]Identidad
}

func NuevosAvisos(auth *Autenticacion) *Avisos {
	return &Avisos{auth: auth, canales: make(map[string]map[chan Aviso]Identidad)}
}

func claveCliente(id uint) string { return "cliente:" + strconv.FormatUint(uint64(id), 10) }
func claveConexion(id Identidad) string {
	if id.Rol == RolCliente {
		return claveCliente(id.ClienteID)
	}
	return "cuenta:" + strconv.FormatUint(uint64(id.CuentaID), 10)
}

func (a *Avisos) suscribir(id Identidad) chan Aviso {
	canal := make(chan Aviso, 8)
	a.mu.Lock()
	defer a.mu.Unlock()
	key := claveConexion(id)
	if a.canales[key] == nil {
		a.canales[key] = make(map[chan Aviso]Identidad)
	}
	a.canales[key][canal] = id
	return canal
}

func (a *Avisos) quitar(id Identidad, canal chan Aviso) {
	a.mu.Lock()
	defer a.mu.Unlock()
	key := claveConexion(id)
	delete(a.canales[key], canal)
	if len(a.canales[key]) == 0 {
		delete(a.canales, key)
	}
	// No cerrar el canal: el receptor sale con el contexto de la conexión.
}

func (a *Avisos) Enviar(clienteID uint, av Aviso) {
	a.mu.Lock()
	defer a.mu.Unlock()
	for canal := range a.canales[claveCliente(clienteID)] {
		select {
		case canal <- av:
		default: /* Cliente lento: se descarta este aviso. */
		}
	}
}

// NuevoCanje avisa solo a las conexiones administrativas.
// El cliente nunca recibe avisos que después tenga que filtrar.
func (a *Avisos) NuevoCanje(av Aviso) {
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, conexiones := range a.canales {
		for canal, identidad := range conexiones {
			if identidad.Rol != RolAdministrador {
				continue
			}
			select {
			case canal <- av:
			default:
			}
		}
	}
}

// Suscribir devuelve el flujo del usuario y la función para quitar la conexión.
func (a *Avisos) Suscribir(id Identidad) (<-chan Aviso, func()) {
	canal := a.suscribir(id)
	return canal, func() { a.quitar(id, canal) }
}
