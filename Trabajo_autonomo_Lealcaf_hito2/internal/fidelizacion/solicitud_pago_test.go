package fidelizacion

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

const rutaSolicitudesPago = "/compras/solicitudes"
const cuerpoSolicitudPago = `{"solicitud_id":"checkout-1","sucursal_id":1,"producto":"combo_cafe_pastel","cupon":" bienvenida10 ","tarjeta_prueba":"4242 4242 4242 4242","cliente_id":999,"monto_centavos":1}`

func TestSolicitudPagoPersistePedidoYColaSinAcreditarPuntos(t *testing.T) {
	e := nuevoEntorno(t)
	dueño := e.cliente(t, "0900000011", "dueño@example.invalid")
	token := e.token(RolCliente, dueño.ID)
	codigo, salida := e.solicitar(http.MethodPost, rutaSolicitudesPago, token, cuerpoSolicitudPago)
	exigirCodigo(t, codigo, http.StatusAccepted, salida)
	pagoID, ok := salida["pago_id"].(string)
	if !ok || pagoID == "" || salida["estado"] != EstadoPagoPendiente || salida["monto_centavos"] != float64(500) {
		t.Fatalf("la solicitud no refleja el precio del servidor y el estado pendiente: %v", salida)
	}

	var pedido SolicitudPago
	if err := e.db.Where("pago_id = ?", pagoID).Take(&pedido).Error; err != nil {
		t.Fatal(err)
	}
	if pedido.ClienteID != dueño.ID || pedido.Cupon != "BIENVENIDA10" {
		t.Fatal("el pedido no conserva el dueño autenticado y el cupón normalizado")
	}
	var fila MensajeColaPago
	if err := e.db.Take(&fila).Error; err != nil {
		t.Fatal(err)
	}
	var evento EventoPagoSolicitado
	if err := json.Unmarshal([]byte(fila.Datos), &evento); err != nil {
		t.Fatal(err)
	}
	if fila.ProcesadoEn != nil || evento.PagoID != pagoID || fila.ID != evento.EventoID ||
		evento.Tipo != tipoPagoSolicitado || evento.MedioPrueba != "aprobacion" ||
		evento.MontoCentavos != pedido.MontoCentavos || evento.Cupon != pedido.Cupon || evento.Moneda != "USD" {
		t.Fatal("el mensaje pendiente no corresponde a la solicitud")
	}
	if strings.Contains(fila.Datos, "4242424242424242") || strings.Contains(fila.Datos, "4242 4242 4242 4242") || strings.Contains(fila.Datos, "cliente_id") {
		t.Fatal("el mensaje contiene la tarjeta o el identificador del cliente")
	}
	var compras, movimientos int64
	if err := e.db.Model(&Compra{}).Count(&compras).Error; err != nil {
		t.Fatal(err)
	}
	if err := e.db.Model(&MovimientoPuntos{}).Count(&movimientos).Error; err != nil {
		t.Fatal(err)
	}
	if compras != 0 || movimientos != 0 {
		t.Fatal("un pago pendiente no debe registrar una compra definitiva ni acreditar puntos")
	}

	codigo, salida = e.solicitar(http.MethodGet, rutaSolicitudesPago+"/"+pagoID, token, "")
	exigirCodigo(t, codigo, http.StatusOK, salida)
	if salida["estado"] != EstadoPagoPendiente {
		t.Fatal("el cliente debe poder consultar su pago pendiente")
	}
	otro := e.cliente(t, "0900000012", "otro@example.invalid")
	codigo, salida = e.solicitar(http.MethodGet, rutaSolicitudesPago+"/"+pagoID, e.token(RolCliente, otro.ID), "")
	exigirCodigo(t, codigo, http.StatusForbidden, salida)
}

func TestSolicitudPagoReintentoNoDuplicaCola(t *testing.T) {
	e := nuevoEntorno(t)
	cliente := e.cliente(t, "0900000011", "cliente@example.invalid")
	token := e.token(RolCliente, cliente.ID)
	codigo, primera := e.solicitar(http.MethodPost, rutaSolicitudesPago, token, cuerpoSolicitudPago)
	exigirCodigo(t, codigo, http.StatusAccepted, primera)
	codigo, segunda := e.solicitar(http.MethodPost, rutaSolicitudesPago, token, cuerpoSolicitudPago)
	exigirCodigo(t, codigo, http.StatusAccepted, segunda)
	if primera["pago_id"] != segunda["pago_id"] {
		t.Fatal("el mismo reintento debe recuperar la solicitud existente")
	}
	distinto := strings.Replace(cuerpoSolicitudPago, "bienvenida10", "OTRO", 1)
	codigo, salida := e.solicitar(http.MethodPost, rutaSolicitudesPago, token, distinto)
	exigirCodigo(t, codigo, http.StatusConflict, salida)

	for _, modelo := range []any{&SolicitudPago{}, &MensajeColaPago{}} {
		var filas int64
		if err := e.db.Model(modelo).Count(&filas).Error; err != nil || filas != 1 {
			t.Fatalf("%T: se esperaba una fila, hay %d: %v", modelo, filas, err)
		}
	}
}

func TestSolicitudPagoUsaElPrecioDelProductoElegido(t *testing.T) {
	e := nuevoEntorno(t)
	cliente := e.cliente(t, "0900000011", "cliente@example.invalid")
	token := e.token(RolCliente, cliente.ID)
	sinCupon := strings.Replace(cuerpoSolicitudPago, `" bienvenida10 "`, `""`, 1)
	for _, caso := range []struct {
		producto string
		centavos float64
	}{
		{"cafe_solo", 200},
		{"pastel_solo", 350},
	} {
		cuerpo := strings.Replace(sinCupon, comboInicial, caso.producto, 1)
		cuerpo = strings.Replace(cuerpo, "checkout-1", "checkout-"+caso.producto, 1)
		codigo, salida := e.solicitar(http.MethodPost, rutaSolicitudesPago, token, cuerpo)
		exigirCodigo(t, codigo, http.StatusAccepted, salida)
		if salida["producto"] != caso.producto || salida["monto_centavos"] != caso.centavos {
			t.Fatalf("la solicitud debe conservar el producto y su precio del servidor: %v", salida)
		}
		distinto := strings.Replace(cuerpo, caso.producto+`","cupon`, comboInicial+`","cupon`, 1)
		codigo, salida = e.solicitar(http.MethodPost, rutaSolicitudesPago, token, distinto)
		exigirCodigo(t, codigo, http.StatusConflict, salida)
	}
	cuerpo := strings.Replace(cuerpoSolicitudPago, comboInicial, "fuera_del_menu", 1)
	codigo, salida := e.solicitar(http.MethodPost, rutaSolicitudesPago, token, cuerpo)
	exigirCodigo(t, codigo, http.StatusBadRequest, salida)
}

func TestSolicitudPagoFallaColaReviertePedido(t *testing.T) {
	e := nuevoEntorno(t)
	cliente := e.cliente(t, "0900000011", "cliente@example.invalid")
	if err := e.db.Exec("CREATE TRIGGER cola_no_disponible BEFORE INSERT ON eventos_pago BEGIN SELECT RAISE(ABORT, 'cola no disponible'); END;").Error; err != nil {
		t.Fatal(err)
	}
	codigo, salida := e.solicitar(http.MethodPost, rutaSolicitudesPago, e.token(RolCliente, cliente.ID), cuerpoSolicitudPago)
	exigirCodigo(t, codigo, http.StatusInternalServerError, salida)
	var pedidos int64
	if err := e.db.Model(&SolicitudPago{}).Count(&pedidos).Error; err != nil || pedidos != 0 {
		t.Fatalf("si falla la cola no debe quedar pedido: filas=%d, error=%v", pedidos, err)
	}
}

func TestSolicitudPagoExigeClienteYMedioSimulado(t *testing.T) {
	e := nuevoEntorno(t)
	codigo, salida := e.solicitar(http.MethodPost, rutaSolicitudesPago, "", cuerpoSolicitudPago)
	exigirCodigo(t, codigo, http.StatusUnauthorized, salida)
	codigo, salida = e.solicitar(http.MethodPost, rutaSolicitudesPago, e.token(RolAdministrador, 0), cuerpoSolicitudPago)
	exigirCodigo(t, codigo, http.StatusForbidden, salida)

	cliente := e.cliente(t, "0900000011", "cliente@example.invalid")
	cuerpo := strings.Replace(cuerpoSolicitudPago, "4242 4242 4242 4242", "medio-no-permitido", 1)
	codigo, salida = e.solicitar(http.MethodPost, rutaSolicitudesPago, e.token(RolCliente, cliente.ID), cuerpo)
	exigirCodigo(t, codigo, http.StatusBadRequest, salida)
}
