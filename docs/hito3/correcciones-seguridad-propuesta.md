# Propuesta B: corrección de avisos y vulnerabilidades

Propuesta histórica del grupo B, autorizada expresamente y aplicada. El texto de propuesta se conserva para trazabilidad; [resultados y versiones finales](pruebas-y-seguridad.md). Backend necesitó x/text 0.42.0 por x/net; crypto 0.57.0, sync 0.23.0 y sys 0.48.0 son transitivas indispensables. Raíz/Pagos utilizan sync 0.22.0. Pruebas, vet y análisis final aprobados, cero vulnerabilidades alcanzables.

## Aviso de pago rechazado

Ensayo real local sobre el binario recibido: el aprobado incluye `tipo` e `id`; el rechazado incluye `tipo`, `pago_id` y `estado`, pero omite `id` porque no existe una compra para ese rechazo. Contradice el apartado 4.3 del enunciado y la guía de pagos, que exigen el identificador del registro en cada aviso. El cobro rechazado y la ausencia de puntos funcionan; no se reescribe Pagos.

Propuesta: un archivo **nuevo**, `Trabajo_autonomo_Lealcaf_hito2/internal/fidelizacion/aviso_json_hito3.go`, con métodos de serialización de Aviso. Solo cuando `ID == 0 && PagoID != ""`, el JSON añadirá `"id": "<pago_id>"`. Los canjes y los pagos aprobados conservan su id numérico actual. `pago_id` se conserva para el frontend existente. La lectura aceptará el id numérico original o, para un aviso de pago, el id de texto que coincida con pago_id. Se agregan pruebas nuevas; no se modifica ninguna prueba anterior.

Fragmento central propuesto:

```go
if aviso.ID == 0 && aviso.PagoID != "" {
    return json.Marshal(struct {
        Tipo string `json:"tipo"`
        ID string `json:"id"`
        PagoID string `json:"pago_id"`
        Estado string `json:"estado,omitempty"`
    }{aviso.Tipo, aviso.PagoID, aviso.PagoID, aviso.Estado})
}
```

Impacto: añade el id faltante del rechazo; no cambia la compra, los puntos, los destinatarios ni el servicio de pagos. Alternativa: dejar el formato actual y documentar el incumplimiento. Requiere permiso aunque el archivo sea nuevo, porque corrige el comportamiento original de serialización.

## Versiones mínimas señaladas por govulncheck

Fuente: corridas locales guardadas en `.hito3-auditoria/vulnerabilidades-*.txt`, usando la base oficial de Go. No se propone `go get -u ./...` ni una actualización masiva.

| Archivos existentes | Cambio concreto propuesto | Motivo |
| --- | --- | --- |
| `go.mod`, `go.sum` de la raíz | `go 1.27.1` → `go 1.27.4`; `golang.org/x/text v0.29.0` → `v0.41.0`; hashes y transitivas indispensables. | Diez vulnerabilidades alcanzables de la biblioteca estándar al analizar el lanzador con Go 1.27.1; corregir también el módulo text requerido. |
| `Trabajo_autonomo_Lealcaf_hito2/go.mod`, `go.sum` | `go 1.27.4`; `golang.org/x/net v0.51.0` → `v0.60.0`; `golang.org/x/text v0.34.0` → `v0.41.0`; `github.com/quic-go/quic-go v0.59.0` → `v0.59.1`; hashes y transitivas indispensables. | Los informes señalan estas versiones corregidas; incluye GO-2026-6859, GO-2026-6629, GO-2026-6617 y GO-2026-5676. |
| `pagos/go.mod`, `go.sum` | `go 1.27.4`; `golang.org/x/text v0.29.0` → `v0.41.0`; hashes y transitivas indispensables. | Diez vulnerabilidades alcanzables entre dependencia y biblioteca estándar. No cambia lógica ni mensajes de Pagos. |
| `Dockerfile`, `pagos/Dockerfile` | `FROM golang:1.27 AS compilacion` → `FROM golang:1.27.4 AS compilacion`. | Fijar el compilador corregido que construye cada binario; mantener las dos etapas y el usuario nonroot. |

Usar `GOTOOLCHAIN=go1.27.4` para las verificaciones locales: descarga un compilador paralelo y no reemplaza la instalación global. Después ejecutar las pruebas de los tres módulos, las de PostgreSQL y `govulncheck ./...` nuevamente. Si una actualización exige un cambio de negocio o rompe compatibilidad, detener esa corrección y presentar el resultado antes de tocar código funcional.

Estos cambios no autorizan despliegues, cambios en bases del proyecto, alteraciones de pruebas existentes ni la reestructuración del criterio 3.4.
