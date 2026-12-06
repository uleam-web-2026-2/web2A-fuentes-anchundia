# Predicción para los criterios 8 y 9

En LealCafé, el registro a pagar es el pedido identificado por la solicitud de compra. Un pedido pendiente todavía no acredita puntos. Para los criterios 8 y 9, prevemos agregar efectivo y hacer que la cancelación invalide cualquier intento pendiente asociado al pedido, incluido uno con tarjeta.

| Archivo previsto | Motivo |
| --- | --- |
| `Trabajo_autonomo_Lealcaf_hito2/internal/fidelizacion/pago_manual.go` | Crear y confirmar pagos en efectivo. El administrador confirma sin comprobante y la vigencia es de dos horas. Reutilizar la creación de la compra y la acreditación de puntos al confirmar. |
| `Trabajo_autonomo_Lealcaf_hito2/internal/fidelizacion/pago_manual_gorm.go` | Guardar los cambios de estado del pedido y el pago en una transacción. Usar el mismo bloqueo para cancelar y confirmar, de forma que solo una transición pueda completarse. |
| `Trabajo_autonomo_Lealcaf_hito2/internal/fidelizacion/repositorio.go` | Declarar las operaciones de persistencia que necesita el servicio para aplicar estas transiciones. |
| `Trabajo_autonomo_Lealcaf_hito2/internal/fidelizacion/solicitud_pago.go` | Asociar el intento de pago al pedido que se mantiene entre reintentos y reutilizar la validación existente de producto y sucursal. |
| `Trabajo_autonomo_Lealcaf_hito2/internal/fidelizacion/solicitud_pago_gorm.go` | Permitir pagar con tarjeta tras vencer el efectivo y rechazar nuevos intentos si el pedido ya se pagó o fue cancelado. Conservar la idempotencia de tarjeta. |
| `Trabajo_autonomo_Lealcaf_hito2/internal/fidelizacion/resultado_pago.go` | Verificar el estado del pedido al recibir un resultado de tarjeta y aplicar la compra y los puntos una sola vez. Un resultado tardío debe respetar la cancelación. |
| `Trabajo_autonomo_Lealcaf_hito2/internal/fidelizacion/db.go` | Migrar los datos que vinculan el pedido, sus intentos y sus estados, conservando las solicitudes existentes. |
| `Trabajo_autonomo_Lealcaf_hito2/internal/fidelizacion/permisos.sql` | Conceder al rol de la API los permisos mínimos para operar sobre los datos nuevos. |
| `Trabajo_autonomo_Lealcaf_hito2/internal/transporte/pago_manual_http.go` | Recibir las solicitudes de efectivo, confirmación y cancelación, con un 409 para una confirmación posterior a la cancelación. |
| `Trabajo_autonomo_Lealcaf_hito2/internal/transporte/rutas_http_hito3.go` | Registrar las rutas en la API principal y aplicar los roles de cliente y administrador. |
| `Trabajo_autonomo_Lealcaf_hito2/internal/transporte/pago_manual_http_test.go` | Agregar `TestCriterio8` y `TestCriterio9` para verificar confirmación, vencimiento con reloj controlado, reintento, prevención de pago doble y cancelación. |
| `docs/openapi.yaml` | Actualizar el contrato con las rutas nuevas, permisos y respuestas. |
