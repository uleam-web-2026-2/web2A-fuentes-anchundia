package transporte

import (
	"fidelizacion/internal/fidelizacion"
	"net/http"
	"strings"
	"testing"
	"time"
)

const comprobantePrueba = `{"comprobante":"FICTICIO-0001"}`

func TestCriterio2_DeUnaExigeAdministradorYComprobante(t *testing.T) {
	e := iniciarEnsayoPago(t)
	pago := e.pedir(t, http.MethodPost, rutaPagoPrueba+"/deuna", e.cliente, efectivoPrueba, 202)
	id := pago["pago_id"].(string)
	if pago["estado"] != "pendiente" || pago["estado_pedido"] != "pendiente" || pago["referencia"] != "DEUNA-"+id {
		t.Fatalf("pago pendiente sin referencia única: %v", pago)
	}
	otraSolicitud := strings.Replace(efectivoPrueba, "pedido-uno", "pedido-dos", 1)
	otro := e.pedir(t, http.MethodPost, rutaPagoPrueba+"/deuna", e.cliente, otraSolicitud, 202)
	if otro["referencia"] == pago["referencia"] {
		t.Fatal("dos pedidos recibieron la misma referencia")
	}
	ruta := rutaPagoPrueba + "/" + id + "/confirmar-deuna"
	e.pedir(t, http.MethodPost, ruta, e.cliente, comprobantePrueba, 403)
	e.pedir(t, http.MethodPost, ruta, e.admin, `{}`, 400)
	e.pedir(t, http.MethodPost, ruta, e.admin, `{"comprobante":"   "}`, 400)
	e.comprobarCompras(t, 0)
	pagado := e.pedir(t, http.MethodPost, ruta, e.admin, comprobantePrueba, 200)
	if pagado["estado_pedido"] != "pagado" || pagado["estado"] != "pagada" {
		t.Fatalf("la confirmación no pagó el pedido: %v", pagado)
	}
	var persistido fidelizacion.SolicitudPago
	if err := e.db.Take(&persistido, "pago_id = ?", id).Error; err != nil || persistido.Comprobante != "FICTICIO-0001" {
		t.Fatalf("falta el comprobante de la confirmación: %v", err)
	}
	e.comprobarCompras(t, 1)
}

func TestCriterio4_PedidoPagadoBloqueaLosTresMedios(t *testing.T) {
	for _, caso := range []struct {
		medio, ruta, cuerpo, confirmacion string
	}{
		{"tarjeta", rutaPagoPrueba, tarjetaPrueba, ""},
		{"efectivo", rutaPagoPrueba + "/efectivo", efectivoPrueba, ""},
		{"deuna", rutaPagoPrueba + "/deuna", efectivoPrueba, comprobantePrueba},
	} {
		t.Run(caso.medio, func(t *testing.T) {
			e := iniciarEnsayoPago(t)
			pago := e.pedir(t, http.MethodPost, caso.ruta, e.cliente, caso.cuerpo, 202)
			id := pago["pago_id"].(string)
			if caso.medio == "tarjeta" {
				e.recibirResultadoTarjeta(t, id)
			} else {
				ruta := rutaPagoPrueba + "/" + id + "/confirmar-" + caso.medio
				e.pedir(t, http.MethodPost, ruta, e.admin, caso.confirmacion, 200)
				e.pedir(t, http.MethodPost, ruta, e.admin, caso.confirmacion, 409)
			}
			e.pedir(t, http.MethodPost, rutaPagoPrueba, e.cliente, tarjetaPrueba, 409)
			e.pedir(t, http.MethodPost, rutaPagoPrueba+"/efectivo", e.cliente, efectivoPrueba, 409)
			e.pedir(t, http.MethodPost, rutaPagoPrueba+"/deuna", e.cliente, efectivoPrueba, 409)
			e.comprobarCompras(t, 1)
		})
	}
}

func TestCriterio5_DeUnaVenceEn24HorasYSePuedeReintentar(t *testing.T) {
	for _, destino := range []struct {
		medio, ruta, cuerpo string
	}{
		{"tarjeta", rutaPagoPrueba, tarjetaPrueba},
		{"deuna", rutaPagoPrueba + "/deuna", efectivoPrueba},
	} {
		t.Run(destino.medio, func(t *testing.T) {
			e := iniciarEnsayoPago(t)
			pago := e.pedir(t, http.MethodPost, rutaPagoPrueba+"/deuna", e.cliente, efectivoPrueba, 202)
			id := pago["pago_id"].(string)
			var persistido fidelizacion.SolicitudPago
			if err := e.db.Take(&persistido, "pago_id = ?", id).Error; err != nil {
				t.Fatal(err)
			}
			vence, err := time.Parse(time.RFC3339Nano, pago["vence_en"].(string))
			if err != nil || vence.Sub(persistido.Fecha) != 24*time.Hour {
				t.Fatalf("vigencia incorrecta: %s (%v)", vence, err)
			}
			if err := e.db.Model(&persistido).Update("fecha", time.Now().Add(-24*time.Hour-time.Minute)).Error; err != nil {
				t.Fatal(err)
			}
			ruta := rutaPagoPrueba + "/" + id
			caduco := e.pedir(t, http.MethodGet, ruta, e.cliente, "", 200)
			if caduco["estado"] != "vencida" || caduco["estado_pedido"] != "pendiente" {
				t.Fatalf("el vencimiento debe dejar el pedido disponible: %v", caduco)
			}
			e.pedir(t, http.MethodPost, ruta+"/confirmar-deuna", e.admin, comprobantePrueba, 409)
			reintento := e.pedir(t, http.MethodPost, destino.ruta, e.cliente, destino.cuerpo, 202)
			if reintento["pago_id"] == id || reintento["solicitud_id"] != pago["solicitud_id"] || reintento["metodo"] != destino.medio {
				t.Fatalf("reintento incorrecto: %v", reintento)
			}
			e.comprobarCompras(t, 0)
		})
	}
}

func TestCriterio9_DeUnaCanceladoRechazaUnComprobanteValido(t *testing.T) {
	e := iniciarEnsayoPago(t)
	pago := e.pedir(t, http.MethodPost, rutaPagoPrueba+"/deuna", e.cliente, efectivoPrueba, 202)
	ruta := rutaPagoPrueba + "/" + pago["pago_id"].(string)
	e.pedir(t, http.MethodPost, ruta+"/cancelar", e.cliente, "", 200)
	e.pedir(t, http.MethodPost, ruta+"/confirmar-deuna", e.admin, comprobantePrueba, 409)
	actual := e.pedir(t, http.MethodGet, ruta, e.cliente, "", 200)
	if actual["estado"] != "anulada" || actual["estado_pedido"] != "cancelado" {
		t.Fatalf("el pedido debe seguir cancelado: %v", actual)
	}
	e.comprobarCompras(t, 0)
}
