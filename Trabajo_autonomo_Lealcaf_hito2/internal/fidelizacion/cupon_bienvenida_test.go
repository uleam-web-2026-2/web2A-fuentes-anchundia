package fidelizacion

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
)

func TestCuponBienvenidaSoloUnaCompraAprobadaPorCliente(t *testing.T) {
	e := nuevoEntorno(t)
	cliente := e.cliente(t, "0900000011", "cupon@example.invalid")
	otro := e.cliente(t, "0900000012", "otro-cupon@example.invalid")
	s := &Servicio{Repo: &RepositorioGORM{DB: e.db}}
	ctx := context.Background()
	entrada := EntradaSolicitudPago{
		SolicitudID: "rechazo", SucursalID: 1, Producto: comboInicial,
		Cupon: " bienvenida10 ", TarjetaPrueba: "4000000000000002",
	}
	estado := func(esperado string) {
		t.Helper()
		actual, err := s.EstadoCuponBienvenida(ctx, Quien{ClienteID: cliente.ID})
		if err != nil || actual != esperado {
			t.Fatalf("esperaba cupón %s, recibí %s: %v", esperado, actual, err)
		}
	}
	resolver := func(pago SolicitudPago, tipo, motivo string, centavos int) {
		t.Helper()
		resultado := ResultadoPago{
			Version: 1, EventoID: "resultado-" + pago.PagoID, Tipo: tipo, PagoID: pago.PagoID,
			Moneda: monedaPago, MontoCentavos: centavos, MotivoCodigo: motivo, OcurridoEn: pago.Fecha,
		}
		datos, err := json.Marshal(resultado)
		if err != nil {
			t.Fatal(err)
		}
		mensaje := MensajeColaPago{ID: resultado.EventoID, Tipo: resultado.Tipo, Datos: string(datos), CreadoEn: pago.Fecha}
		if err := e.db.Create(&mensaje).Error; err != nil {
			t.Fatal(err)
		}
		if ok, err := s.ProcesarResultadoPago(ctx); err != nil || !ok {
			t.Fatalf("no se procesó el resultado: %v", err)
		}
	}
	estado("disponible")
	rechazado, err := s.SolicitarPagoCompra(ctx, cliente.ID, entrada)
	if err != nil {
		t.Fatal(err)
	}
	estado("pendiente")
	entrada.SolicitudID = "aprobacion"
	entrada.TarjetaPrueba = "4242424242424242"
	if _, err := s.SolicitarPagoCompra(ctx, cliente.ID, entrada); !errors.Is(err, ErrCuponBienvenidaPendiente) {
		t.Fatalf("se esperaba conflicto con el pago pendiente: %v", err)
	}
	exigirFilasPago(t, e, &SolicitudPago{}, 1)
	resolver(rechazado, tipoPagoRechazado, "tarjeta_rechazada", 0)
	estado("disponible")
	aprobado, err := s.SolicitarPagoCompra(ctx, cliente.ID, entrada)
	if err != nil {
		t.Fatal(err)
	}
	resolver(aprobado, tipoPagoAprobado, "", 450)
	estado("usado")
	repetido, err := s.SolicitarPagoCompra(ctx, cliente.ID, entrada)
	if err != nil || repetido.PagoID != aprobado.PagoID || repetido.Estado != EstadoPagoPagado {
		t.Fatalf("la solicitud original debe seguir siendo idempotente: %+v %v", repetido, err)
	}
	entrada.SolicitudID = "segunda-compra"
	if _, err := s.SolicitarPagoCompra(ctx, cliente.ID, entrada); !errors.Is(err, ErrCuponBienvenidaUsado) {
		t.Fatalf("un pedido nuevo no debe reutilizar el cupón: %v", err)
	}
	exigirFilasPago(t, e, &SolicitudPago{}, 2)
	if _, err := s.SolicitarPagoCompra(ctx, otro.ID, entrada); err != nil {
		t.Fatalf("otro cliente conserva su cupón: %v", err)
	}
	entrada.Cupon = ""
	if _, err := s.SolicitarPagoCompra(ctx, cliente.ID, entrada); err != nil {
		t.Fatalf("el cliente aún puede comprar sin cupón: %v", err)
	}
}
