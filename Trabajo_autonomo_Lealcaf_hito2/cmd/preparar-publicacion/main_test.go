package main

import (
	"errors"
	"strings"
	"testing"

	"fidelizacion/internal/fidelizacion"
	"github.com/glebarez/sqlite"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func TestLeerCredencialesValidaCaracteresYBytes(t *testing.T) {
	for _, caso := range []struct {
		nombre string
		clave  string
		valido bool
	}{
		{nombre: "admin-hito3", clave: strings.Repeat("é", 12), valido: true},
		{nombre: "admin-hito3", clave: strings.Repeat("é", 11)},
		{nombre: "admin-hito3", clave: strings.Repeat("é", 37)},
		{nombre: "admin-hito3", clave: strings.Repeat(" ", 12)},
		{nombre: "admin hito3", clave: strings.Repeat("a", 12)},
	} {
		valores := map[string]string{
			"LEALCAFE_ADMIN_USUARIO":  caso.nombre,
			"LEALCAFE_ADMIN_PASSWORD": caso.clave,
		}
		acceso, err := leerCredenciales(func(variable string) string { return valores[variable] })
		if (err == nil) != caso.valido {
			t.Fatalf("validación incorrecta para usuario %q con clave de %d bytes", caso.nombre, len(caso.clave))
		}
		if caso.valido && (acceso.usuario != caso.nombre || acceso.clave != caso.clave) {
			t.Fatal("alteró las credenciales válidas")
		}
	}
}

func TestGarantizarAdministradorConservaCuentasExistentes(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	conexion, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conexion.Close() })
	if err := db.AutoMigrate(&fidelizacion.Cliente{}, &fidelizacion.Cuenta{}); err != nil {
		t.Fatal(err)
	}

	acceso := credenciales{usuario: "admin-hito3", clave: strings.Repeat("a", 12)}
	if err := garantizarAdministrador(db, acceso); err != nil {
		t.Fatal(err)
	}
	var anterior fidelizacion.Cuenta
	if err := db.Where("usuario = ?", acceso.usuario).First(&anterior).Error; err != nil {
		t.Fatal(err)
	}
	if anterior.Rol != fidelizacion.RolAdministrador || anterior.ClienteID != nil ||
		bcrypt.CompareHashAndPassword([]byte(anterior.PasswordHash), []byte(acceso.clave)) != nil {
		t.Fatal("la cuenta inicial no es un administrador válido")
	}
	if err := garantizarAdministrador(db, acceso); err != nil {
		t.Fatal(err)
	}
	claveDistinta := credenciales{usuario: acceso.usuario, clave: strings.Repeat("b", 12)}
	if err := garantizarAdministrador(db, claveDistinta); !errors.Is(err, errCuenta) {
		t.Fatalf("debía rechazar el cambio de clave existente, recibió %v", err)
	}

	cliente := fidelizacion.Cuenta{Usuario: "cliente-hito3", Rol: fidelizacion.RolCliente, PasswordHash: anterior.PasswordHash}
	if err := db.Create(&cliente).Error; err != nil {
		t.Fatal(err)
	}
	if err := garantizarAdministrador(db, credenciales{usuario: cliente.Usuario, clave: acceso.clave}); !errors.Is(err, errCuenta) {
		t.Fatalf("debía rechazar cambiar el rol de la cuenta cliente, recibió %v", err)
	}

	var cuentas []fidelizacion.Cuenta
	if err := db.Order("id").Find(&cuentas).Error; err != nil {
		t.Fatal(err)
	}
	if len(cuentas) != 2 || cuentas[0].ID != anterior.ID || cuentas[0].Rol != anterior.Rol ||
		cuentas[0].PasswordHash != anterior.PasswordHash || cuentas[1].ID != cliente.ID || cuentas[1].Rol != cliente.Rol {
		t.Fatal("una repetición o un conflicto alteró las cuentas existentes")
	}
}
