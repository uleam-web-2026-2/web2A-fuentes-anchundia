package fidelizacion

import (
	"context"
	"crypto/rand"
	"errors"
	"net/mail"
	"strings"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
)

var ErrCorreoRegistrado = errors.New("el correo ya está registrado")

type EntradaRegistro struct {
	Nombre         string `json:"nombre"`
	Correo         string `json:"correo"`
	Password       string `json:"password"`
	Origen         string `json:"origen"`
	AceptaContacto bool   `json:"acepta_contacto"`
}

func (s *Servicio) RegistrarCliente(ctx context.Context, entrada EntradaRegistro) (uint, error) {
	nombre := strings.TrimSpace(entrada.Nombre)
	if nombre == "" || utf8.RuneCountInString(nombre) > 100 {
		return 0, errorConMensaje(ErrDatosInvalidos, "escribe un nombre de hasta 100 caracteres")
	}
	correo := strings.ToLower(strings.TrimSpace(entrada.Correo))
	direccion, err := mail.ParseAddress(correo)
	if len(correo) > 100 || err != nil || direccion.Address != correo || direccion.Name != "" {
		return 0, errorConMensaje(ErrDatosInvalidos, "escribe un correo válido de hasta 100 bytes")
	}
	if utf8.RuneCountInString(entrada.Password) < 8 || len(entrada.Password) > 72 || strings.TrimSpace(entrada.Password) == "" {
		return 0, errorConMensaje(ErrDatosInvalidos, "la contraseña debe tener al menos 8 caracteres y hasta 72 bytes")
	}
	origen := strings.ToLower(strings.TrimSpace(entrada.Origen))
	switch origen {
	case "", "tiktok", "instagram", "facebook", "linkedin", "prueba":
	default:
		return 0, errorConMensaje(ErrDatosInvalidos, "origen de registro inválido")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(entrada.Password), bcrypt.DefaultCost)
	if err != nil {
		return 0, err
	}
	// El campo heredado exige unicidad y 10 caracteres; la web genera un código interno.
	cliente := Cliente{Cedula: "W" + rand.Text()[:9], Nombre: nombre, Correo: correo, OrigenRegistro: origen}
	if entrada.AceptaContacto {
		consentimiento := ahora().UTC()
		cliente.FechaConsentimientoContacto = &consentimiento
	}
	return s.Repo.CrearCuentaCliente(ctx, cliente, string(hash))
}
