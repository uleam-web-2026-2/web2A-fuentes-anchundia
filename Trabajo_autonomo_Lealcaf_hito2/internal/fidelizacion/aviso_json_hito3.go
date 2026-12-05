package fidelizacion

import (
	"encoding/json"
	"errors"
	"strings"
)

// MarshalJSON conserva los ids numéricos existentes. Un rechazo no crea compra:
// su identificador de registro es el pago_id, que se incluye también como id.
func (aviso Aviso) MarshalJSON() ([]byte, error) {
	type alias Aviso
	if aviso.ID == 0 && aviso.PagoID != "" {
		return json.Marshal(struct {
			Tipo   string `json:"tipo"`
			ID     string `json:"id"`
			PagoID string `json:"pago_id"`
			Estado string `json:"estado,omitempty"`
		}{aviso.Tipo, aviso.PagoID, aviso.PagoID, aviso.Estado})
	}
	return json.Marshal(alias(aviso))
}

// UnmarshalJSON admite el formato numérico anterior y el identificador de texto
// de un aviso de pago, sin cambiar el tipo del campo ID del modelo original.
func (aviso *Aviso) UnmarshalJSON(datos []byte) error {
	var entrada struct {
		Tipo   string          `json:"tipo"`
		ID     json.RawMessage `json:"id"`
		PagoID string          `json:"pago_id"`
		Estado string          `json:"estado"`
	}
	if err := json.Unmarshal(datos, &entrada); err != nil {
		return err
	}
	salida := Aviso{Tipo: entrada.Tipo, PagoID: entrada.PagoID, Estado: entrada.Estado}
	if len(entrada.ID) > 0 && string(entrada.ID) != "null" {
		if err := json.Unmarshal(entrada.ID, &salida.ID); err != nil {
			var id string
			if json.Unmarshal(entrada.ID, &id) != nil || !strings.HasPrefix(entrada.Tipo, "pago_") || id == "" || id != entrada.PagoID {
				return errors.New("identificador de aviso inválido")
			}
		}
	}
	*aviso = salida
	return nil
}
