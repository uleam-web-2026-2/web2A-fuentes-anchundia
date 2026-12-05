package fidelizacion

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"
)

func TestResultadoInvalidoNoBloqueaUnPagoValido(t *testing.T) {
	for _, caso := range []string{"json roto", "solicitud inexistente"} {
		t.Run(caso, func(t *testing.T) {
			e := nuevoEntorno(t)
			datos := "no es JSON"
			if caso == "solicitud inexistente" {
				b, err := json.Marshal(ResultadoPago{Version: 1, EventoID: "resultado-inexistente", Tipo: tipoPagoAprobado, PagoID: "inexistente", MontoCentavos: 450, Moneda: "USD", OcurridoEn: time.Now().UTC()})
				if err != nil {
					t.Fatal(err)
				}
				datos = string(b)
			}
			mal := MensajeColaPago{ID: "resultado-inexistente", Tipo: tipoPagoAprobado, Datos: datos, CreadoEn: time.Now().Add(-time.Minute)}
			if err := e.db.Create(&mal).Error; err != nil {
				t.Fatal(err)
			}
			cliente, _ := crearResultadoDePrueba(t, e, "4242 4242 4242 4242", tipoPagoAprobado, 450, "")
			s := &Servicio{Repo: &RepositorioGORM{DB: e.db}}
			for range 2 {
				ok, err := s.ProcesarResultadoPago(context.Background())
				if err != nil || !ok {
					t.Fatalf("no avanzó la cola: %v", err)
				}
			}
			var mensaje MensajeColaPago
			if err := e.db.Where("id = ?", mal.ID).Take(&mensaje).Error; err != nil || mensaje.ProcesadoEn == nil {
				t.Fatalf("no confirmó descarte: %v", err)
			}
			exigirFilasPago(t, e, &Compra{}, 1)
			exigirFilasPago(t, e, &MovimientoPuntos{}, 1)
			puntos, err := s.ConsultarPuntos(cliente.ID, RolCliente, cliente.ID)
			if err != nil || puntos.Saldo != 4 {
				t.Fatalf("saldo=%d error=%v", puntos.Saldo, err)
			}
		})
	}
}

func TestSolicitudConDatosInconsistentesNoSeDescartaComoDesconocida(t *testing.T){
	e:=nuevoEntorno(t)
	solicitud:=SolicitudPago{PagoID:"pago-sin-cliente",ClienteID:909,SolicitudID:"solicitud-909",SucursalID:1,Producto:comboInicial,MontoCentavos:500,Estado:EstadoPagoPendiente,Fecha:time.Now()}
	if err:=e.db.Create(&solicitud).Error;err!=nil{t.Fatal(err)}
	resultado:=ResultadoPago{Version:1,EventoID:"resultado-pago-sin-cliente",Tipo:tipoPagoAprobado,PagoID:solicitud.PagoID,MontoCentavos:450,Moneda:"USD",OcurridoEn:time.Now().UTC()}
	b,err:=json.Marshal(resultado);if err!=nil{t.Fatal(err)}
	mensaje:=MensajeColaPago{ID:resultado.EventoID,Tipo:resultado.Tipo,Datos:string(b),CreadoEn:resultado.OcurridoEn};if err:=e.db.Create(&mensaje).Error;err!=nil{t.Fatal(err)}
	s:=&Servicio{Repo:&RepositorioGORM{DB:e.db}}
	ok,err:=s.ProcesarResultadoPago(context.Background());if ok||!errors.Is(err,ErrNoEncontrado){t.Fatalf("no debe confirmar una solicitud conocida con datos inconsistentes: %v",err)}
	var pendiente MensajeColaPago;if err:=e.db.Where("id = ?",mensaje.ID).Take(&pendiente).Error;err!=nil||pendiente.ProcesadoEn!=nil{t.Fatal("se perdió el mensaje pendiente")}
}
