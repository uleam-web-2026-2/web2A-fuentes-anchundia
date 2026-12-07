# Preparación de defensa

Guion del enunciado, apartado 10: doce minutos; ensayar en menos de once. Esta guía no sustituye las capturas públicas, las cinco personas ni el cambio del cliente real.

## Qué hace LealCafé

Permite comprar un combo, acumular puntos una sola vez al aprobar el pago y solicitar recompensas. Administración registra ventas y atiende canjes. La API conserva sus reglas; Pagos es un proceso con datos propios y cola; GraphQL consulta reportes; la IA recomienda sin escribir; MCP permite usar el mismo negocio con los permisos del usuario.

## Preguntas conocidas del docente

| Pregunta | Mostrar en el código |
| --- | --- |
| 1. ¿Por qué cola y no llamada directa? | internal/fidelizacion/solicitud_pago_gorm.go, GuardarSolicitudPago: solicitud y MensajeColaPago se guardan en la misma transacción. La API devuelve 202. |
| 2. ¿Qué pasa si llega dos veces? | pagos/postgres.go, guardarUnaVez: PRIMARY KEY pago_id, INSERT ON CONFLICT y recuperación del resultado. Luego resultado_pago.go aplica solo desde pendiente. Mostrar prueba PostgreSQL original y ensayo de reenvío. |
| 3. ¿Por qué WS y quién recibe? | fidelizacion/avisos.go, Enviar, NuevoCanje y Suscribir seleccionan destinatarios por cliente. transporte/ws.go autentica y mantiene la conexión. servicio.go notifica después del commit. El ensayo local de MCP permite ver el aviso y comprobar que otro cliente no lo recibe. |
| 4. ¿Por qué GraphQL y dónde revisa el rol? | transporte/graphql_hito3.go y extensiones/registrar.go: transporte.Autenticar + transporte.SoloRol(administrador), y dos resolvers que delegan a reportes.Servicio. REST conserva comandos. |
| 5. ¿Qué impide consultas excesivas? | validarConsulta en graphql_hito3.go: árbol sintáctico, 8 niveles, 200 unidades, expansiones y ciclos de fragmentos. No es contar llaves de un texto. |
| 6. ¿Dónde otro origen y 429? | transporte/middleware.go: CORS usa orígenes explícitos; ipDeUsuario decide cuándo confiar en CF-Connecting-IP. transporte/limite_login.go: LimitarLogin permite cinco intentos por minuto. transporte/ws.go y middleware.go ocultan tokens en los logs. |
| 7. ¿Qué problema humano tenía raíz en API? | Pendiente de cinco pruebas reales: mostrar un commit verdadero con su diff, posterior a la prueba. No usar cambios técnicos de Codex como si fueran problemas observados por usuarios. |
| 8. ¿Qué impide que MCP haga más? | herramientas.actor extrae identidad del token; quien_hito3.go aplica permiso y delega a la operación original. Un cliente obtiene 403 antes de cambiar estado; el aviso procede del mismo servicio. |
| 9. ¿Si cambia proveedor IA? | asistente.Modelo, modelos.Elegir y PROVEEDOR_IA. Cambiar una variable para Gemini/Groq; un proveedor nuevo necesita un adaptador. No reescribir el negocio. |

## Cambio sorpresa

| Sorteo | Archivos a localizar; qué se agregaría o modificaría |
| --- | --- |
| A. Campo en entidad principal | Nueva migración; modelos.go (entidad); DTO exportado en dtos.go y alias/frontera en transporte/dtos_http_hito3.go; consultas.sql/repositorio; docs/openapi.yaml. Explicar que una migración nueva conserva datos. |
| B. Estado nuevo | ValidarTransicion en servicio.go; nueva prueba del negocio; restricción de base si corresponde; contrato; avisos existentes. La validación ocurre antes de escribir y el aviso después del commit. |
| C. Reporte nuevo | docs/esquema.graphql; campo/resolver en graphql_hito3.go; servicio en reportes; consulta parametrizada en almacen/reportes.go; el mismo guardia de rol del endpoint. |

No implementar estos cambios por adelantado. Señalar el archivo y la función reales durante la defensa; decir qué sería nuevo y qué se modificaría.

## Cómo explicar las pruebas

Separar las pruebas de negocio con falso (sin base), HTTP con httptest, SQL con PostgreSQL, recorrido técnico con cuentas ficticias y pruebas humanas reales. Un workflow preparado no significa CI ejecutada en GitHub. Un proveedor falso valida protocolo y fallos, pero no prueba la disponibilidad ni la latencia de una clave real. La nota no se deduce de que haya archivos.

El CI debe asociarse a su rama y commit: una ejecución correcta de `hito3` no certifica `main` ni un despliegue posterior. La revisión del 5 de diciembre encontró ejecuciones correctas para `64fae86` y `3847687`; comprobar nuevamente el commit al integrar.

Para repetir permisos y avisos sin depender de servicios externos, seguir el [ensayo local MCP/WebSocket](ensayo-mcp-local.md). Su informe no acredita Claude, usuarios reales ni resultados de campaña.
