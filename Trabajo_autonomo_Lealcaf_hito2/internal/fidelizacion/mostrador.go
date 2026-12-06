package fidelizacion

import (
	"context"
	"crypto/sha256"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

var ErrSolicitudMostrador = errorConMensaje(ErrDatosInvalidos, "la solicitud ya se usó con otros datos")
var referenciaMostrador = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
var telefonoMostrador = regexp.MustCompile(`^[+0-9 ()-]{0,25}$`)
var separarTelefono = strings.NewReplacer("+", "", " ", "", "(", "", ")", "", "-", "")

const origenMostrador = "mostrador"

type CoincidenciaClientePresencial struct {
	ID     uint   `json:"id"`
	Nombre string `json:"nombre"`
}

func normalizarTelefonoMostrador(texto string) (string, error) {
	numero := separarTelefono.Replace(texto)
	if !telefonoMostrador.MatchString(texto) || len(numero) < 7 || len(numero) > 15 {
		return "", errorConMensaje(ErrDatosInvalidos, "Ingresa un teléfono válido de 7 a 15 dígitos.")
	}
	if strings.HasPrefix(numero, "593") && (len(numero) == 11 || len(numero) == 12) {
		numero = "0" + numero[3:]
	}
	return numero, nil
}

type EntradaClientePresencial struct {
	SolicitudID string `json:"solicitud_id"`
	Nombre      string `json:"nombre"`
	Telefono    string `json:"telefono"`
}
type EntradaCanjeMostrador struct {
	SolicitudID     string `json:"solicitud_id"`
	RecompensaID    uint   `json:"recompensa_id"`
	SucursalID      uint   `json:"sucursal_id"`
	PuntosEsperados int    `json:"puntos_esperados"`
}

// Puerto específico: las reglas permanecen en el servicio, también con el adaptador sqlc.
type TransaccionMostrador interface {
	RepositorioTransaccion
	RecompensaActiva(uint) (Recompensa, error)
	CrearCanje(*Canje) error
	GuardarReferenciaMostrador(ReferenciaCanjeMostrador) error
	BuscarCanjeMostrador(uint, string) (Canje, bool, error)
}

func (s *Servicio) RegistrarClientePresencial(ctx context.Context, q Quien, e EntradaClientePresencial) (uint, error) {
	if !q.Administra {
		return 0, ErrProhibido
	}
	e.Nombre = strings.TrimSpace(e.Nombre)
	if !referenciaMostrador.MatchString(e.SolicitudID) || e.Nombre == "" || utf8.RuneCountInString(e.Nombre) > 100 {
		return 0, ErrDatosInvalidos
	}
	telefono, err := normalizarTelefonoMostrador(strings.TrimSpace(e.Telefono))
	if err != nil {
		return 0, err
	}
	// Identificadores internos de compatibilidad: no son cédulas ni correos de contacto.
	huella := sha256.Sum256([]byte(e.SolicitudID))
	cliente := Cliente{Cedula: fmt.Sprintf("M%x", huella[:])[:10], Nombre: e.Nombre, Telefono: telefono, Correo: "presencial-" + e.SolicitudID + "@cliente.invalid", OrigenRegistro: origenMostrador}
	return s.Repo.CrearClientePresencial(ctx, cliente)
}

func (s *Servicio) BuscarClientesPresenciales(ctx context.Context, q Quien, telefono string) ([]CoincidenciaClientePresencial, error) {
	if !q.Administra {
		return nil, ErrProhibido
	}
	numero, err := normalizarTelefonoMostrador(strings.TrimSpace(telefono))
	if err != nil {
		return nil, err
	}
	numeros := []string{numero}
	if strings.HasPrefix(numero, "0") && (len(numero) == 9 || len(numero) == 10) {
		numeros = append(numeros, "593"+numero[1:])
	}
	return s.Repo.ClientesPresencialesPorTelefono(ctx, numeros)
}

func (s *Servicio) CanjearEnMostrador(ctx context.Context, q Quien, clienteID uint, e EntradaCanjeMostrador) (Canje, bool, error) {
	if !q.Administra {
		return Canje{}, false, ErrProhibido
	}
	if clienteID == 0 || !referenciaMostrador.MatchString(e.SolicitudID) || e.RecompensaID == 0 || e.SucursalID == 0 || e.PuntosEsperados <= 0 {
		return Canje{}, false, ErrDatosInvalidos
	}
	var resultado Canje
	repetido := false
	err := s.Repo.EnMostrador(ctx, func(repo TransaccionMostrador) error {
		cliente, err := repo.Cliente(clienteID, true)
		if err != nil {
			return err
		}
		anterior, existe, err := repo.BuscarCanjeMostrador(clienteID, e.SolicitudID)
		if err != nil {
			return err
		}
		if existe {
			if anterior.RecompensaID != e.RecompensaID || anterior.SucursalID != e.SucursalID || anterior.PuntosUtilizados != e.PuntosEsperados {
				return ErrSolicitudMostrador
			}
			resultado = anterior
			repetido = true
			return nil
		}
		if !cliente.Activo {
			return ErrClienteInactivo
		}
		if err := validarSucursalActiva(repo, e.SucursalID); err != nil {
			return err
		}
		recompensa, err := repo.RecompensaActiva(e.RecompensaID)
		if err != nil {
			return err
		}
		if recompensa.PuntosNecesarios <= 0 || recompensa.PuntosNecesarios != e.PuntosEsperados {
			return errorConMensaje(ErrDatosInvalidos, "el costo de la recompensa cambió; vuelve a consultar")
		}
		saldo, err := repo.Saldo(clienteID)
		if err != nil {
			return err
		}
		if saldo < recompensa.PuntosNecesarios {
			return puntosInsuficientes(saldo, recompensa.PuntosNecesarios)
		}
		resultado = Canje{ClienteID: clienteID, RecompensaID: e.RecompensaID, SucursalID: e.SucursalID, PuntosUtilizados: recompensa.PuntosNecesarios, Estado: EstadoConfirmado, Fecha: ahora()}
		if err := repo.CrearCanje(&resultado); err != nil {
			return err
		}
		if err := repo.GuardarReferenciaMostrador(ReferenciaCanjeMostrador{ClienteID: clienteID, SolicitudID: e.SolicitudID, CanjeID: resultado.ID}); err != nil {
			return err
		}
		return repo.CrearMovimiento(&MovimientoPuntos{ClienteID: clienteID, CanjeID: &resultado.ID, Tipo: TipoCanje, Puntos: -resultado.PuntosUtilizados, Fecha: resultado.Fecha})
	})
	if err == nil && !repetido {
		if s.avisos != nil {
			s.avisos.Enviar(clienteID, Aviso{Tipo: "estado_cambiado", ID: resultado.ID, Estado: resultado.Estado})
		}
		if s.nuevos != nil {
			s.nuevos.NuevoCanje(Aviso{Tipo: "canje_nuevo", ID: resultado.ID, Estado: resultado.Estado})
		}
	}
	return resultado, repetido, err
}
