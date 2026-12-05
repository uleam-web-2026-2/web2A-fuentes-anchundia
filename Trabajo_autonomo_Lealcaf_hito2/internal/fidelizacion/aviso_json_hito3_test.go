package fidelizacion

import (
	"encoding/json"
	"testing"
)

func TestAvisoPagoRechazadoIncluyeTipoEID(t *testing.T) {
	a := Aviso{Tipo: "pago_rechazado", PagoID: "pago-42", Estado: EstadoPagoRechazado}
	b, err := json.Marshal(a)
	if err != nil {
		t.Fatal(err)
	}
	var campos map[string]any
	if err := json.Unmarshal(b, &campos); err != nil {
		t.Fatal(err)
	}
	if campos["id"] != "pago-42" || campos["tipo"] != "pago_rechazado" || campos["pago_id"] != "pago-42" {
		t.Fatalf("%s", b)
	}
	var vuelta Aviso
	if err := json.Unmarshal(b, &vuelta); err != nil || vuelta != a {
		t.Fatalf("%+v %v", vuelta, err)
	}
}
func TestAvisoNumericoConservaSuFormato(t *testing.T) {
	a := Aviso{Tipo: "estado_cambiado", ID: 7, Estado: EstadoConfirmado}
	b, err := json.Marshal(a)
	if err != nil {
		t.Fatal(err)
	}
	var campos map[string]any
	_ = json.Unmarshal(b, &campos)
	if campos["id"] != float64(7) {
		t.Fatalf("%s", b)
	}
	var vuelta Aviso
	if err := json.Unmarshal(b, &vuelta); err != nil || vuelta != a {
		t.Fatal(err)
	}
}
