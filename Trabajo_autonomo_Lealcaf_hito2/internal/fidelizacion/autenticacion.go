package fidelizacion

import (
	"errors"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"strconv"
	"strings"
	"time"
)

var (
	ErrCredencialesInvalidas = errors.New("usuario o contraseña incorrectos")
	ErrTokenInvalido         = errors.New("token inválido o vencido")
	claveFicticia, _         = bcrypt.GenerateFromPassword([]byte("cuenta-inexistente-no-iniciar"), bcrypt.DefaultCost)
)

type Identidad struct {
	CuentaID  uint
	Rol       string
	ClienteID uint
}

type claimsAcceso struct {
	Rol       string `json:"rol"`
	ClienteID uint   `json:"cliente_id"`
	jwt.RegisteredClaims
}

type Autenticacion struct {
	db       *gorm.DB
	secreto  []byte
	duracion time.Duration
}

func NuevaAutenticacion(db *gorm.DB, secreto string, duracion time.Duration) (*Autenticacion, error) {
	if db == nil {
		return nil, errors.New("la autenticación necesita una base de datos")
	}
	if len([]byte(secreto)) < 32 || strings.TrimSpace(secreto) == "" {
		return nil, errors.New("JWT_SECRET debe contener al menos 32 bytes; genere una clave local y no la suba al repositorio")
	}
	if duracion <= 0 {
		return nil, errors.New("JWT_TTL debe ser una duración positiva")
	}
	return &Autenticacion{db: db, secreto: []byte(secreto), duracion: duracion}, nil
}

func (a *Autenticacion) IniciarSesion(usuario, password string) (Cuenta, error) {
	var cuenta Cuenta
	usuario = strings.TrimSpace(usuario)
	err := a.db.Where("usuario = ?", usuario).First(&cuenta).Error
	correo := strings.ToLower(usuario)
	if errors.Is(err, gorm.ErrRecordNotFound) && correo != usuario && strings.Contains(correo, "@") {
		err = a.db.Where("usuario = ?", correo).First(&cuenta).Error
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		_ = bcrypt.CompareHashAndPassword(claveFicticia, []byte(password))
		return Cuenta{}, ErrCredencialesInvalidas
	}
	if err != nil {
		return Cuenta{}, err
	}
	if bcrypt.CompareHashAndPassword([]byte(cuenta.PasswordHash), []byte(password)) != nil {
		return Cuenta{}, ErrCredencialesInvalidas
	}
	return cuenta, nil
}

func (a *Autenticacion) EmitirToken(cuenta Cuenta) (string, error) {
	if cuenta.ID == 0 || (cuenta.Rol != RolCliente && cuenta.Rol != RolAdministrador) ||
		(cuenta.Rol == RolCliente && (cuenta.ClienteID == nil || *cuenta.ClienteID == 0)) {
		return "", errors.New("la cuenta no tiene una identidad válida")
	}
	var clienteID uint
	if cuenta.ClienteID != nil {
		clienteID = *cuenta.ClienteID
	}
	inicio := time.Now()
	claims := claimsAcceso{Rol: cuenta.Rol, ClienteID: clienteID, RegisteredClaims: jwt.RegisteredClaims{
		Issuer: "lealcaf", Subject: strconv.FormatUint(uint64(cuenta.ID), 10),
		Audience: jwt.ClaimStrings{"lealcaf-api"}, IssuedAt: jwt.NewNumericDate(inicio),
		ExpiresAt: jwt.NewNumericDate(inicio.Add(a.duracion)),
	}}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(a.secreto)
}

func (a *Autenticacion) ValidarToken(texto string) (Identidad, error) {
	if len(texto) == 0 || len(texto) > 8192 {
		return Identidad{}, ErrTokenInvalido
	}
	claims := &claimsAcceso{}
	token, err := jwt.ParseWithClaims(texto, claims, func(t *jwt.Token) (any, error) {
		return a.secreto, nil
	}, jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired(),
		jwt.WithIssuer("lealcaf"), jwt.WithAudience("lealcaf-api"), jwt.WithIssuedAt())
	if err != nil || token == nil || !token.Valid || claims.IssuedAt == nil || claims.ExpiresAt == nil ||
		!claims.ExpiresAt.After(claims.IssuedAt.Time) {
		return Identidad{}, ErrTokenInvalido
	}
	id64, err := strconv.ParseUint(claims.Subject, 10, strconv.IntSize)
	if err != nil || id64 == 0 {
		return Identidad{}, ErrTokenInvalido
	}
	var cuenta Cuenta
	if err := a.db.First(&cuenta, uint(id64)).Error; err != nil {
		return Identidad{}, ErrTokenInvalido
	}
	var clienteID uint
	if cuenta.ClienteID != nil {
		clienteID = *cuenta.ClienteID
	}
	if (cuenta.Rol != RolCliente && cuenta.Rol != RolAdministrador) || claims.Rol != cuenta.Rol ||
		claims.ClienteID != clienteID || (cuenta.Rol == RolCliente && clienteID == 0) {
		return Identidad{}, ErrTokenInvalido
	}
	return Identidad{CuentaID: cuenta.ID, Rol: cuenta.Rol, ClienteID: clienteID}, nil
}
