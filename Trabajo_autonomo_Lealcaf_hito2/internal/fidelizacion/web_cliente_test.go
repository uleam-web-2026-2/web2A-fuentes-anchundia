package fidelizacion

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"
)

func TestRegistroPublicoCreaPerfilYCuentaSinPedirCedula(t *testing.T) {
	e := nuevoEntorno(t)
	cuerpo := `{"nombre":" Ana de prueba ","correo":"Ana@Example.Invalid","password":"clave-ficticia","origen":"tiktok","acepta_contacto":true,"rol":"administrador"}`
	codigo, salida := e.solicitar(http.MethodPost, "/registro", "", cuerpo)
	exigirCodigo(t, codigo, http.StatusCreated, salida)
	id := uint(salida["cliente_id"].(float64))
	if len(salida) != 1 {
		t.Fatal("el registro debe responder solamente con el identificador del cliente")
	}

	var cliente Cliente
	if err := e.db.First(&cliente, id).Error; err != nil {
		t.Fatal(err)
	}
	if cliente.Nombre != "Ana de prueba" || cliente.Correo != "ana@example.invalid" || !cliente.Activo ||
		cliente.OrigenRegistro != "tiktok" || cliente.FechaConsentimientoContacto == nil ||
		len(cliente.Cedula) != 10 || !strings.HasPrefix(cliente.Cedula, "W") {
		t.Fatal("los datos del registro y el consentimiento no coinciden")
	}

	var cuenta Cuenta
	if err := e.db.Where("usuario = ?", cliente.Correo).Take(&cuenta).Error; err != nil {
		t.Fatal(err)
	}
	if cuenta.Rol != RolCliente || cuenta.ClienteID == nil || *cuenta.ClienteID != id ||
		bcrypt.CompareHashAndPassword([]byte(cuenta.PasswordHash), []byte("clave-ficticia")) != nil {
		t.Fatal("se esperaba una cuenta cliente vinculada con la contraseña almacenada como hash")
	}
	codigo, salida = e.solicitar(http.MethodPost, "/login", "", `{"usuario":"Ana@Example.Invalid","password":"clave-ficticia"}`)
	exigirCodigo(t, codigo, http.StatusOK, salida)
	if salida["rol"] != RolCliente || salida["cliente_id"] != float64(id) {
		t.Fatal("la cuenta nueva debe iniciar sesión como cliente")
	}
	codigo, salida = e.solicitar(http.MethodPost, "/registro", "", cuerpo)
	exigirCodigo(t, codigo, http.StatusConflict, salida)
}

func TestRegistroRechazaDatosInvalidosYRevierteColisionDeCuenta(t *testing.T) {
	e := nuevoEntorno(t)
	valida := `{"nombre":"Prueba","correo":"ana@example.invalid","password":"clave-ficticia"}`
	for _, cuerpo := range []string{
		strings.Replace(valida, "ana@example.invalid", "correo-invalido", 1),
		strings.Replace(valida, "clave-ficticia", strings.Repeat("á", 37), 1),
		strings.Replace(valida, "clave-ficticia", "corta", 1),
		strings.TrimSuffix(valida, "}") + `,"origen":"otro"}`,
	} {
		codigo, salida := e.solicitar(http.MethodPost, "/registro", "", cuerpo)
		exigirCodigo(t, codigo, http.StatusBadRequest, salida)
	}
	e.cuenta("ana@example.invalid", "clave-original", RolAdministrador, 0)
	codigo, salida := e.solicitar(http.MethodPost, "/registro", "", valida)
	exigirCodigo(t, codigo, http.StatusConflict, salida)

	var clientes int64
	if err := e.db.Model(&Cliente{}).Count(&clientes).Error; err != nil || clientes != 0 {
		t.Fatalf("el registro debe revertirse si ya hay una cuenta: filas=%d, error=%v", clientes, err)
	}
}

func TestPanelListaPagosRecientesSoloComoAdministrador(t *testing.T) {
	e := nuevoEntorno(t)
	cliente := e.cliente(t, "0900000011", "cliente@example.invalid")
	codigo, salida := e.solicitar(http.MethodGet, rutaSolicitudesPago, "", "")
	exigirCodigo(t, codigo, http.StatusUnauthorized, salida)
	codigo, salida = e.solicitar(http.MethodGet, rutaSolicitudesPago, e.token(RolCliente, cliente.ID), "")
	exigirCodigo(t, codigo, http.StatusForbidden, salida)

	admin := e.token(RolAdministrador, 0)
	codigo, salida = e.solicitar(http.MethodGet, rutaSolicitudesPago, admin, "")
	exigirCodigo(t, codigo, http.StatusOK, salida)
	if lista, ok := salida["solicitudes"].([]any); !ok || len(lista) != 0 {
		t.Fatal("el panel sin actividad debe responder con una lista vacía")
	}

	fecha := time.Now()
	for i := range 52 {
		solicitud := SolicitudPago{
			PagoID: fmt.Sprintf("pago-%02d", i), SolicitudID: fmt.Sprintf("ref-%02d", i),
			ClienteID: cliente.ID, SucursalID: 1, Producto: comboInicial, MontoCentavos: precioComboCentavos,
			MedioPrueba: "aprobacion", Estado: EstadoPagoPendiente, Fecha: fecha.Add(time.Duration(i) * time.Minute),
		}
		if err := e.db.Create(&solicitud).Error; err != nil {
			t.Fatal(err)
		}
	}
	codigo, salida = e.solicitar(http.MethodGet, rutaSolicitudesPago, admin, "")
	exigirCodigo(t, codigo, http.StatusOK, salida)
	lista, ok := salida["solicitudes"].([]any)
	if !ok || len(lista) != 50 {
		t.Fatal("el panel debe entregar los 50 pagos más recientes")
	}
	primero := lista[0].(map[string]any)
	ultimo := lista[len(lista)-1].(map[string]any)
	if primero["pago_id"] != "pago-51" || ultimo["pago_id"] != "pago-02" ||
		primero["estado"] != EstadoPagoPendiente || primero["moneda"] != "USD" ||
		primero["monto_centavos"] != float64(precioComboCentavos) || primero["cliente_id"] != float64(cliente.ID) ||
		primero["fecha"] == nil || len(primero) != 8 {
		t.Fatal("el resumen debe respetar el orden y exponer solo los datos del contrato")
	}
}

func TestSelectorWebSoloListaSucursalesActivas(t *testing.T) {
	e := nuevoEntorno(t)
	if err := e.db.Model(&e.norte).Update("activa", false).Error; err != nil {
		t.Fatal(err)
	}
	codigo, salida := e.solicitar(http.MethodGet, "/sucursales", "", "")
	exigirCodigo(t, codigo, http.StatusUnauthorized, salida)
	cliente := e.cliente(t, "0900000011", "cliente@example.invalid")
	codigo, salida = e.solicitar(http.MethodGet, "/sucursales", e.token(RolCliente, cliente.ID), "")
	exigirCodigo(t, codigo, http.StatusOK, salida)
	lista := salida["sucursales"].([]any)
	if len(lista) != 1 {
		t.Fatal("el selector debe listar solo las sucursales activas")
	}
	centro := lista[0].(map[string]any)
	if len(centro) != 2 || centro["id"] != float64(e.centro.ID) || centro["nombre"] != e.centro.Nombre {
		t.Fatal("la sucursal debe mostrar id y nombre")
	}
}
