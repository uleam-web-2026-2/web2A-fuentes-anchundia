package embudo

import (
	"context"
	"crypto/rand"
	"errors"
	"regexp"
	"time"
)

var ErrDatos = errors.New("datos de origen inválidos")
var ErrConflicto = errors.New("la visita no puede asociarse a esta cuenta")
var identificador = regexp.MustCompile(`^[A-Za-z0-9_-]{20,64}$`)

type Conteo struct {
	Origen       string `json:"origen"`
	Llegaron     int    `json:"llegaron"`
	Registraron  int    `json:"registraron"`
	Convirtieron int    `json:"convirtieron"`
}
type Repositorio interface {
	Crear(context.Context, string, string) error
	Asociar(context.Context, string, uint) error
	Contar(context.Context, time.Time, time.Time) ([]Conteo, error)
}
type Servicio struct{ Repo Repositorio }

func (s Servicio) Llegada(ctx context.Context, origen string) (string, error) {
	switch origen {
	case "tiktok", "instagram", "facebook", "linkedin", "prueba":
	default:
		return "", ErrDatos
	}
	id := rand.Text()
	return id, s.Repo.Crear(ctx, id, origen)
}
func (s Servicio) Asociar(ctx context.Context, id string, clienteID uint) error {
	if clienteID == 0 || !identificador.MatchString(id) {
		return ErrDatos
	}
	return s.Repo.Asociar(ctx, id, clienteID)
}
