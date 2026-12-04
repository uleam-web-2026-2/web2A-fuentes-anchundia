package fidelizacion

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"
)

func crearResultadoDePrueba(t *testing.T, e *entorno, tarjeta, tipo string, importe int, motivo string) (Cliente, ResultadoPago) {
	t.Helper()
	cliente := e.cliente(t, "0900000011", "dueno-pago@example.invalid")
	token := e.token(RolCliente, cliente.ID)
	cuerpo := strings.Replace(cuerpoSolicitudPago, "4242 4242 4242 4242", tarjeta, 1)
	codigo, respuesta := e.solicitar(http.MethodPost, rutaSolicitudesPago, token, cuerpo)
	exigirCodigo(t, codigo, http.StatusAccepted, respuesta)
	pagoID, ok := respuesta["pago_id"].(string)
	if !ok || pagoID == "" {
		t.Fatalf("la respuesta no identifica el pago: %v", respuesta)
	}

	resultado := ResultadoPago{
		Version: 1, EventoID: "resultado-" + pagoID, Tipo: tipo, PagoID: pagoID,
		MontoCentavos: importe, Moneda: "USD", OcurridoEn: time.Now().UTC(), MotivoCodigo: motivo,
	}
	datos, err := json.Marshal(resultado)
	if err != nil {
		t.Fatal(err)
	}
	mensaje := MensajeColaPago{ID: resultado.EventoID, Tipo: resultado.Tipo, Datos: string(datos), CreadoEn: resultado.OcurridoEn}
	if err := e.db.Create(&mensaje).Error; err != nil {
		t.Fatal(err)
	}
	return cliente, resultado
}

func exigirFilasPago(t *testing.T, e *entorno, modelo any, esperadas int64) {
	t.Helper()
	var cantidad int64
	if err := e.db.Model(modelo).Count(&cantidad).Error; err != nil || cantidad != esperadas {
		t.Fatalf("%T: esperadas %d filas, obtenidas %d: %v", modelo, esperadas, cantidad, err)
	}
}

func TestResultadoPagoAprobadoAcreditaUnaSolaVezYAvisaAlDueno(t *testing.T) {
	e := nuevoEntorno(t)
	cliente, resultado := crearResultadoDePrueba(t, e, "4242 4242 4242 4242", tipoPagoAprobado, 450, "")
	avisador := &avisadorFalso{verificar: func() {
		// La conexión de prueba es única: leer desde fuera de la transacción
		// comprueba que los cambios están visibles cuando llega el aviso.
		ctx, cancelar := context.WithTimeout(context.Background(), time.Second)
		defer cancelar()
		var solicitud SolicitudPago
		if err := e.db.WithContext(ctx).Where("pago_id = ?", resultado.PagoID).Take(&solicitud).Error; err != nil || solicitud.Estado != EstadoPagoPagado {
			t.Fatalf("la compra no se había confirmado al enviar el aviso: %v", err)
		}
	}}
	s := &Servicio{Repo: &RepositorioGORM{DB: e.db}}
	s.AvisarCon(avisador)
	procesado, err := s.ProcesarResultadoPago(context.Background())
	if err != nil || !procesado {
		t.Fatalf("no se aplicó la aprobación: %v", err)
	}

	var compra Compra
	if err := e.db.Take(&compra).Error; err != nil {
		t.Fatal(err)
	}
	if compra.ClienteID != cliente.ID || compra.Total != 4.5 {
		t.Fatalf("compra acreditada con propietario o monto incorrecto: %+v", compra)
	}
	var movimiento MovimientoPuntos
	if err := e.db.Take(&movimiento).Error; err != nil {
		t.Fatal(err)
	}
	if movimiento.Puntos != 4 || movimiento.CompraID == nil || *movimiento.CompraID != compra.ID {
		t.Fatalf("puntos incorrectos para el importe final: %+v", movimiento)
	}
	esperado := entregaFalsa{cliente.ID, Aviso{Tipo: tipoPagoAprobado, ID: compra.ID, PagoID: resultado.PagoID, Estado: EstadoPagoPagado}}
	if len(avisador.entregas) != 1 || avisador.entregas[0] != esperado {
		t.Fatalf("aviso incorrecto: %+v", avisador.entregas)
	}

	// Reentrega real del mismo mensaje después del primer commit.
	if err := e.db.Model(&MensajeColaPago{}).Where("id = ?", resultado.EventoID).Update("procesado_en", nil).Error; err != nil {
		t.Fatal(err)
	}
	procesado, err = s.ProcesarResultadoPago(context.Background())
	if err != nil || !procesado {
		t.Fatalf("no se confirmó el mensaje repetido: %v", err)
	}
	exigirFilasPago(t, e, &Compra{}, 1)
	exigirFilasPago(t, e, &MovimientoPuntos{}, 1)
	if len(avisador.entregas) != 1 {
		t.Fatal("se envió un segundo aviso por el mismo resultado")
	}
	codigo, respuesta := e.solicitar(http.MethodGet, rutaSolicitudesPago+"/"+resultado.PagoID, e.token(RolCliente, cliente.ID), "")
	exigirCodigo(t, codigo, http.StatusOK, respuesta)
	if respuesta["estado"] != EstadoPagoPagado || respuesta["monto_pagado_centavos"] != float64(450) || respuesta["compra_id"] != float64(compra.ID) {
		t.Fatalf("la consulta no refleja la compra pagada: %v", respuesta)
	}
}

func TestResultadoPagoRechazadoNoAcreditaPuntos(t *testing.T) {
	e := nuevoEntorno(t)
	cliente, resultado := crearResultadoDePrueba(t, e, "4000 0000 0000 0002", tipoPagoRechazado, 0, "tarjeta_rechazada")
	s := &Servicio{Repo: &RepositorioGORM{DB: e.db}}
	avisador := &avisadorFalso{}
	s.AvisarCon(avisador)
	procesado, err := s.ProcesarResultadoPago(context.Background())
	if err != nil || !procesado {
		t.Fatalf("no se aplicó el rechazo: %v", err)
	}
	exigirFilasPago(t, e, &Compra{}, 0)
	exigirFilasPago(t, e, &MovimientoPuntos{}, 0)
	esperado := entregaFalsa{cliente.ID, Aviso{Tipo: tipoPagoRechazado, PagoID: resultado.PagoID, Estado: EstadoPagoRechazado}}
	if len(avisador.entregas) != 1 || avisador.entregas[0] != esperado {
		t.Fatalf("el dueño no recibió el aviso de rechazo: %+v", avisador.entregas)
	}
	codigo, respuesta := e.solicitar(http.MethodGet, rutaSolicitudesPago+"/"+resultado.PagoID, e.token(RolCliente, cliente.ID), "")
	exigirCodigo(t, codigo, http.StatusOK, respuesta)
	if respuesta["estado"] != EstadoPagoRechazado || respuesta["motivo_codigo"] != "tarjeta_rechazada" {
		t.Fatalf("respuesta de rechazo incompleta: %v", respuesta)
	}
	if _, existe := respuesta["compra_id"]; existe {
		t.Fatal("un rechazo no corresponde a una compra registrada")
	}
}

func TestResultadoPagoFalloDePuntosRevierteCompraYConservaMensaje(t *testing.T) {
	e := nuevoEntorno(t)
	_, resultado := crearResultadoDePrueba(t, e, "4242 4242 4242 4242", tipoPagoAprobado, 450, "")
	if err := e.db.Exec("CREATE TRIGGER no_acreditar BEFORE INSERT ON movimiento_puntos BEGIN SELECT RAISE(ABORT, 'sin puntos'); END;").Error; err != nil {
		t.Fatal(err)
	}
	s := &Servicio{Repo: &RepositorioGORM{DB: e.db}}
	avisador := &avisadorFalso{}
	s.AvisarCon(avisador)
	if procesado, err := s.ProcesarResultadoPago(context.Background()); procesado || err == nil {
		t.Fatalf("se esperaba un rollback: procesado=%t err=%v", procesado, err)
	}
	exigirFilasPago(t, e, &Compra{}, 0)
	exigirFilasPago(t, e, &MovimientoPuntos{}, 0)
	var solicitud SolicitudPago
	if err := e.db.Where("pago_id = ?", resultado.PagoID).Take(&solicitud).Error; err != nil || solicitud.Estado != EstadoPagoPendiente {
		t.Fatalf("la solicitud debe seguir pendiente: %+v %v", solicitud, err)
	}
	var mensaje MensajeColaPago
	if err := e.db.Where("id = ?", resultado.EventoID).Take(&mensaje).Error; err != nil || mensaje.ProcesadoEn != nil {
		t.Fatalf("el resultado debe quedar pendiente para reintento: %v", err)
	}
	if len(avisador.entregas) != 0 {
		t.Fatal("un rollback no debe enviar aviso")
	}
}
