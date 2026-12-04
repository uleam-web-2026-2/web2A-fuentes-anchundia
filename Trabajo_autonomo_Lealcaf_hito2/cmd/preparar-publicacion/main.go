package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"fidelizacion/internal/fidelizacion"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var (
	formatoUsuario = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]{2,63}$`)
	errPropietario = errors.New("ejecuta las migraciones y usa las credenciales del propietario de las tablas")
	errCuenta      = errors.New("la cuenta existente no coincide con la configuración del administrador")
	errPreparacion = errors.New("no se pudo completar la inicialización de la base")
)

type credenciales struct {
	usuario string
	clave   string
}

func main() {
	ctx, cancelar := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancelar()
	if err := ejecutar(ctx); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("Administrador, catálogo y sucursal preparados para la publicación.")
}

func ejecutar(ctx context.Context) error {
	acceso, err := leerCredenciales(os.Getenv)
	if err != nil {
		return err
	}
	db, err := fidelizacion.ConectarMigracionEntorno()
	if err != nil {
		return errors.New("no se pudo conectar a PostgreSQL con las credenciales de migración")
	}
	conexion, err := db.DB()
	if err != nil {
		return errPreparacion
	}
	defer conexion.Close()
	return preparar(ctx, db, acceso)
}

func leerCredenciales(leer func(string) string) (credenciales, error) {
	usuario := strings.TrimSpace(leer("LEALCAFE_ADMIN_USUARIO"))
	if !formatoUsuario.MatchString(usuario) {
		return credenciales{}, errors.New("LEALCAFE_ADMIN_USUARIO debe tener entre 3 y 64 caracteres alfanuméricos, puntos, guiones o guiones bajos, comenzando por una letra o un número")
	}
	clave := leer("LEALCAFE_ADMIN_PASSWORD")
	if !utf8.ValidString(clave) || utf8.RuneCountInString(clave) < 12 || len(clave) > 72 || strings.TrimSpace(clave) == "" {
		return credenciales{}, errors.New("LEALCAFE_ADMIN_PASSWORD debe tener al menos 12 caracteres y como máximo 72 bytes")
	}
	return credenciales{usuario: usuario, clave: clave}, nil
}

func preparar(ctx context.Context, db *gorm.DB, acceso credenciales) error {
	conexion := db.Session(&gorm.Session{Logger: logger.Default.LogMode(logger.Silent)}).WithContext(ctx)
	err := conexion.Transaction(func(tx *gorm.DB) error {
		// Comparte la exclusión de la migración para evitar arranques simultáneos.
		if err := tx.Exec("SELECT pg_advisory_xact_lock(20261028, 2)").Error; err != nil {
			return errPreparacion
		}
		var propias int
		const verificarPropietario = `SELECT COUNT(*) FROM pg_catalog.pg_class
			WHERE oid IN (pg_catalog.to_regclass('public.cuenta'),
				pg_catalog.to_regclass('public.recompensas'),
				pg_catalog.to_regclass('public.sucursals'))
			AND pg_catalog.pg_get_userbyid(relowner) = current_user`
		if err := tx.Raw(verificarPropietario).Scan(&propias).Error; err != nil {
			return errPreparacion
		}
		if propias != 3 {
			return errPropietario
		}
		if err := garantizarAdministrador(tx, acceso); err != nil {
			return err
		}

		catalogo := []fidelizacion.Recompensa{
			{Nombre: "Café filtrado", Descripcion: "Una taza de café filtrado de la casa", PuntosNecesarios: 4, Activa: true},
			{Nombre: "Capuchino", Descripcion: "Un capuchino con espuma de leche", PuntosNecesarios: 8, Activa: true},
			{Nombre: "Porción de pastel del día", Descripcion: "Una porción de nuestro pastel del día", PuntosNecesarios: 12, Activa: true},
		}
		for _, recompensa := range catalogo {
			if err := tx.Where("nombre = ?", recompensa.Nombre).FirstOrCreate(&recompensa).Error; err != nil {
				return errPreparacion
			}
		}
		return tx.Model(&fidelizacion.Sucursal{}).
			Where("id = ? AND nombre = ? AND direccion = ?", 1, "Centro", "Local principal; actualizar dirección").
			Update("direccion", "Centro de Manta, Manabí").Error
	})
	// Nunca registrar errores del driver, que pueden contener datos de conexión.
	switch {
	case err == nil, errors.Is(err, errCuenta), errors.Is(err, errPropietario):
		return err
	default:
		return errPreparacion
	}
}

func garantizarAdministrador(tx *gorm.DB, acceso credenciales) error {
	var cuenta fidelizacion.Cuenta
	err := tx.Where("usuario = ?", acceso.usuario).First(&cuenta).Error
	switch {
	case err == nil:
		if cuenta.Rol != fidelizacion.RolAdministrador || cuenta.ClienteID != nil ||
			bcrypt.CompareHashAndPassword([]byte(cuenta.PasswordHash), []byte(acceso.clave)) != nil {
			return errCuenta
		}
		return nil
	case !errors.Is(err, gorm.ErrRecordNotFound):
		return errPreparacion
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(acceso.clave), bcrypt.DefaultCost)
	if err != nil {
		return errPreparacion
	}
	cuenta = fidelizacion.Cuenta{
		Usuario:      acceso.usuario,
		PasswordHash: string(hash),
		Rol:          fidelizacion.RolAdministrador,
	}
	if err := tx.Create(&cuenta).Error; err != nil {
		return errPreparacion
	}
	return nil
}
