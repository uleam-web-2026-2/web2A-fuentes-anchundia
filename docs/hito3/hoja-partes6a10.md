## 6. Los reportes de GraphQL

POST /graphql, con Bearer y rol administrador. Sin sesión: 401; cliente: 403. Ambas consultas usan PostgreSQL del negocio, sin leer las tablas de Pagos.

```graphql
query Reportes($desde: String!, $hasta: String!) {
  ventas(desde: $desde, hasta: $hasta) { fecha estado cantidad totalCentavos }
  recompensasMasCanjeadas(desde: $desde, hasta: $hasta) { id nombre cantidad }
}
```

Variables ilustrativas: `{"desde":"2026-12-01","hasta":"2026-12-03"}`. Las fechas son inclusivas en Ecuador; el filtro opcional estado de ventas admite pagada, pendiente o rechazada. Solo se suman ingresos de compras aprobadas; las solicitudes pendientes/rechazadas no generan ingresos ni duplican las compras. El ranking cuenta canjes confirmados.

El esquema está en docs/esquema.graphql. Profundidad máxima 8 y complejidad máxima 200 sobre el árbol sintáctico, incluidas expansiones de fragmentos. El esquema es plano: no permite anidación arbitraria; el ensayo de complejidad envía 201 alias de un reporte para superar el límite. Prueba: TestGraphQLRechazaComplejidadFragmentosYCiclos. Rechaza también ciclos de fragmentos y más de una operación por petición.

## 7. La IA

Función: recomendar recompensas del catálogo según los puntos actuales. Cliente autenticado, `POST /recompensas/recomendar`, cuerpo `{"texto":"Quiero una recompensa de café"}`. La respuesta devuelve saldo, recomendada_id y opciones con puntos_faltantes/puede_canjear. No guarda canjes ni modifica puntos; identificadores ajenos al catálogo se rechazan.

Proveedores: Google Gemini y Groq. Selección: PROVEEDOR_IA=gemini o groq; modelos GEMINI_MODELO y GROQ_MODELO. Claves GEMINI_API_KEY/GROQ_API_KEY solo en el servidor. Sin clave configurada, 503 sin enviar la preferencia. Tiempo máximo al modelo: 4 segundos. Cuota: LIMITE_IA_POR_HORA, valor predeterminado **10 llamadas por hora por cuenta**, configurable de 1 a 20; la siguiente da 429 y otra cuenta conserva su propia cuota. La cuota es local al proceso y se reinicia al reiniciar la instancia; no se afirma un límite distribuido.

Los formatos de ambas APIs se probaron con proveedores falsos. La verificación con claves reales sigue pendiente y no se sustituye por esos ensayos.

MCP: /mcp dentro de la API, SDK oficial v1.8.0, Streamable HTTP. Acepta Bearer o ?token=; valida el mismo JWT y oculta la credencial antes del registro. El endpoint de salud es /salud de la API.

| Herramienta | Hace | Escribe | Argumentos ilustrativos | Restricción |
| --- | --- | --- | --- | --- |
| consultar_puntos | Saldo de la persona autenticada | No | `{}` | Solo cuenta con cliente asociado; no recibe otro cliente_id |
| listar_recompensas | Catálogo activo | No | `{}` | Requiere sesión |
| ver_canje | Consulta un canje permitido | No | `{"id":1}` | Un cliente no ve canjes ajenos |
| solicitar_canje | Solicita a nombre del actor | Sí | `{"recompensa_id":1,"sucursal_id":1}` | Solo cliente; reglas de saldo y sucursal existentes |
| cambiar_estado_canje | Confirma o cancela | Sí | `{"id":1,"estado":"confirmado"}` | Solo administrador; transición inválida 422 |

Los identificadores del ejemplo deben sustituirse por registros existentes del ensayo. Las herramientas llaman al servicio, no a la base. Inspector/Claude y una acción en lenguaje natural sobre la publicación: pendientes. Procedimiento en docs/hito3/mcp.md.

## 8. El embudo

Publicación real: **pendiente**. Analítica preparada: Cloudflare Web Analytics, permitido por el apartado 3.4; identificador real y verificación de carga pendientes. No se ha publicado en ninguna red ni se han inventado visitas.

Se persiste el primer origen reconocido en el navegador sin guardar JWT. La tabla eventos_conversion guarda origen, llegada_en, registro_en y operacion_en. La asociación usa el cliente del token y la fecha/origen del registro. Solo un cambio a pagada con BIENVENIDA10 registra conversión; los rechazos no cuentan, y se conserva la primera conversión por cliente.

| Desde la publicación hasta el cierre | Base propia | Analítica externa | Red social |
| --- | --- | --- | --- |
| Llegadas | Pendiente | Pendiente | Clics pendientes |
| Registros | Pendiente | Referencia externa pendiente | No aplica |
| Usuarios que completaron con cupón | Pendiente | Debe haber al menos esas visitas | Debe haber al menos esos clics |

La consulta de conteo excluye origen prueba. El equipo y el curso no cuentan como usuarios reales: los ensayos se hacen en bases separadas. Las capturas y fechas reales van en docs/hito3/red_social/. Las plantillas de cinco personas, aún sin respuestas, están en docs/hito3/pruebas/.

## 9. El cambio anunciado

Pendiente del pedido real que el documento sitúa el 6 de diciembre a las 08:00. No se ha creado prediccion.md ni una implementación anticipada. Tras recibir el pedido, primero commit propio con predicción; después rama cambio-del-cliente, aceptación y PR «Cambio del cliente» hacia la principal antes del lunes 7 a las 23:59.

| Predicho | Tocado de verdad | Motivo de diferencia |
| --- | --- | --- |

Enlace al PR: pendiente.

## 10. Recuadro de cumplimiento

- ☐ Todo publicado con HTTPS.
- ☑ Contrato canónico nuevo sin «(plan)», validado localmente sin errores ni avisos.
- ☐ Cliente completo de los dos roles verificado en publicación; sí probado localmente con navegador y datos sintéticos.
- ☐ Cinco pruebas con sus cambios reales.
- ☐ Embudo medido con analítica de un tercero.
- ☑ Pagos aparte, con su cola, verificado en entorno local aislado.
- ☑ Pendiente con Pagos caído y cobro una sola vez, verificado localmente.
- ☑ WebSocket con sesión e aislamiento, verificado localmente.
- ☑ Reportes GraphQL con límite, verificados localmente con PostgreSQL.
- ☑ 401, 403, CORS y 429 verificados localmente; falta repetir desde Render.
- ☐ IA desde servidor con dos proveedores reales; adaptadores y manejo de fallos probados con proveedores falsos.
- ☐ MCP publicado y demostrado en asistente; permisos y transporte probados localmente.
- ☐ PR del cambio con predicción previa.
- ☐ Integración continua real en GitHub en verde; workflow preparado y verificaciones locales ejecutadas.

Las marcas locales no declaran cumplidas las comprobaciones públicas o humanas. Véanse auditoria.md y pruebas-y-seguridad.md.
