# Hito 3 · LealCafé

Borrador de trabajo del Hito 3. Este corte local abarca el cliente web y la compra simulada desde la solicitud hasta su resultado.

## 1. Direcciones y acceso

Estado: implementación local verificada; publicación externa pendiente de autorización y configuración real. No hay direcciones públicas inventadas.

| Pieza | Local con Compose completo | HTTPS publicado |
| --- | --- | --- |
| API | http://localhost:8080 | Pendiente |
| Pagos | http://localhost:8081 | Pendiente |
| Cliente | http://localhost:5173 | Pendiente |
| MCP | http://localhost:8080/mcp; salud en /salud de la API | Pendiente |
| Contrato | http://localhost:5173/docs/api.html con el complemento Compose | Pendiente |
| Registro | Cliente /#cuenta; API POST /registro | Pendiente |
| Privacidad | /privacidad.html en el cliente | Pendiente |

Las cuentas sintéticas locales son cliente y cliente2 (rol cliente, personas distintas) y admin (administrador), creadas por la semilla solo con DEMO_DATA=true. Las contraseñas se configuran en el entorno privado y no se publican aquí. Las cuentas dedicadas de la demostración pública y su acceso para el docente están pendientes; no usar cuentas personales.

Petición de cambio de estado: administrador, `PATCH /canjes/{id}/estado`, cuerpo `{"estado":"confirmado"}` o `{"estado":"cancelado"}`. Usar un canje solicitado real del ensayo. Un cliente en esa misma ruta recibe 403. Sin token, una ruta protegida recibe 401.

Excepción legítima a «Datos creíbles»: **prueba**, exclusivamente por la pasarela simulada y las tarjetas ficticias que el propio docente exige mostrar como «Pago de prueba» (guía 1 §5 y enunciado §4.1). `ref=prueba` corresponde al ensayo automático; no se cuenta como campaña real. No se autoriza usar «test», «asdf» u otros textos de relleno.


## 2. El cliente

El cliente es una web adaptable con código en `cliente/`. La [portada de prueba](http://localhost:5173/?ref=prueba) muestra el combo de café con pastel por USD 5,00 y el cupón `BIENVENIDA10`. El registro pide nombre, correo y contraseña, y enlaza la página de privacidad. El acceso al panel usa el rol que devuelve la API al iniciar sesión. La [guía de arranque](hito3/pagos.md) describe cómo levantar la web, la API y Pagos.

En la compra el cliente elige una sucursal y un medio de pago simulado. El cupón válido baja el total a USD 4,50. La API registra la solicitud en estado pendiente; la web actualiza el resultado y vuelve a consultar el saldo al aprobarse. El panel de administración consulta las solicitudes recientes, atiende canjes, registra ventas de mostrador y consulta el saldo de clientes.

El registro guarda la etiqueta de origen válida recibida por el enlace. `ref=prueba` identifica el ensayo. La campaña pública, las métricas y la evaluación de usabilidad se documentarán a partir de las pruebas reales.

| Pantalla o sección (rol) | API | Carga | Sin datos | Error general |
| --- | --- | --- | --- | --- |
| `/#cuenta` · iniciar sesión (público) | `POST /login` | Iniciando sesión… | Formulario en blanco | No pudimos iniciar sesión. Inténtalo de nuevo. |
| `/#cuenta` · crear cuenta (público) | `POST /registro` | Creando la cuenta… | Formulario en blanco | No pudimos crear la cuenta. Inténtalo de nuevo. |
| `/#compra` · sucursal (ambos roles) | `GET /sucursales` | Cargando sucursales… | No hay sucursales activas. | No se pudieron cargar las sucursales. |
| `/#compra` · pedido (cliente) | `POST /compras/solicitudes`, `GET /compras/solicitudes/{id}`, `/ws` | Enviando solicitud de pago… | Aún no tienes un pago en esta sesión. | No pudimos confirmar el envío. Reintenta sin cambiar la solicitud. / No pudimos consultar el estado del pago. Inténtalo de nuevo. |
| `/#movimientos` · mis puntos (cliente) | `GET /clientes/{id}/puntos` | Cargando puntos… | Aún no hay movimientos de puntos. | No pudimos cargar los puntos. Inténtalo de nuevo. |
| `/#recompensas` · catálogo y canje (cliente) | `GET /recompensas`, `POST /canjes` | Cargando recompensas… / Solicitando canje… | Aún no hay recompensas disponibles. | No pudimos cargar las recompensas. Inténtalo de nuevo. / No pudimos solicitar el canje. Inténtalo de nuevo. |
| `/#canje-propio` · consultar canje (cliente) | `GET /canjes/{id}`, `/ws` | Consultando canje… | Campo de número en blanco | No pudimos consultar el canje. Inténtalo de nuevo. |
| `/#admin-pagos` · pagos recientes (administrador) | `GET /compras/solicitudes` | Cargando pagos… | Aún no hay pagos de prueba. | No pudimos cargar los pagos. Inténtalo de nuevo. |
| `/#admin-canjes` · canjes (administrador) | `GET /canjes`, `PATCH /canjes/{id}/estado`, `/ws` | Cargando canjes… / Actualizando canje… | No hay canjes para este filtro. | No pudimos cargar los canjes. Inténtalo de nuevo. / No pudimos actualizar el canje. Inténtalo de nuevo. |
| `/#form-venta` · venta de mostrador (administrador) | `GET /sucursales`, `POST /compras` | Registrando venta… | Formulario en blanco | No pudimos registrar la venta. Inténtalo de nuevo. |
| `/#puntos-admin` · puntos de un cliente (administrador) | `GET /clientes/{id}/puntos` | Cargando puntos… | Aún no hay movimientos de puntos. | No pudimos cargar los puntos. Inténtalo de nuevo. |

Los formularios muestran el mensaje de la API cuando una validación específica impide completar la acción. La página `/privacidad.html` es estática.

En la comprobación local con PostgreSQL se creó una cuenta de prueba desde el navegador, se verificaron ambos roles y se comprobó el aviso de pago con el trabajador detenido y reiniciado. El cupón dejó el cobro en USD 4,50 y acreditó cuatro puntos. El rechazo mantuvo el saldo. También se registró una venta de mostrador y se confirmó un canje, con aviso y saldo actualizado en la pantalla del cliente.

### Ampliación integrada con autorización

| Pantalla o sección (rol) | API | Carga | Sin datos | Error general |
| --- | --- | --- | --- | --- |
| /#informacion-hito3 (ambos roles; perfil propio en cliente) | GET /clientes/{id}; GET /sucursales/{id} | Cargando información… | Indica los números para consultar la información. | No pudimos consultar la información. Inténtalo de nuevo. |
| /#asistente-hito3 (cliente) | POST /recompensas/recomendar | Consultando recomendaciones… | No hay recompensas disponibles en este momento. | El asistente no está disponible. Puedes consultar el catálogo. |
| /#reportes-hito3 (administrador) | POST /graphql, ambas consultas de la parte 6 | Cargando reportes… | No hay operaciones en este periodo. | No pudimos cargar los reportes. Inténtalo de nuevo. |
| Portada y registro (público/cliente) | POST /embudo/visitas; POST /embudo/asociar al ingresar | El flujo de registro conserva sus estados originales | Sin referencia reconocida no se registra llegada de campaña | Un fallo de medición no impide registrarse ni comprar |
| MCP Inspector o Claude (actor autenticado) | POST /mcp | Estado del cliente MCP | Catálogo o consulta vacía según negocio | Rechazo 401/403/422 según sesión, permiso o transición |

Los componentes nuevos reutilizan las clases CSS existentes. La sesión continúa en memoria y se retiran sus paneles al salir. El contrato canónico nuevo es docs/openapi.yaml y su HTML docs/api.html; el contrato recibido en el módulo se conserva como corte histórico.

## 3. Matriz rol × ruta

Rutas disponibles en este corte local. El servidor aplica los permisos en cada petición.

| Ruta de la API | Acceso | Pantalla o uso |
| --- | --- | --- |
| `GET /salud` | Público | Comprobación operativa de la API y su base. |
| `POST /registro` | Público | Crear cuenta. |
| `POST /login` | Público | Iniciar sesión. |
| `GET /clientes/{id}/puntos` | Cliente dueño y administrador | Mis puntos y consulta por número de cliente. |
| `GET /sucursales` | Cliente y administrador | Sucursal de compra, canje o venta de mostrador. |
| `GET /recompensas` | Cliente y administrador | Recompensas del cliente. |
| `POST /compras/solicitudes` | Cliente | Pedir el combo con pago simulado. |
| `GET /compras/solicitudes/{id}` | Cliente dueño y administrador | Estado de un pago. |
| `GET /compras/solicitudes` | Administrador | Pagos de prueba recientes. |
| `POST /compras` | Administrador | Registrar venta de mostrador. |
| `POST /canjes` | Cliente | Solicitar una recompensa. |
| `GET /canjes/{id}` | Cliente dueño y administrador | Consultar un canje por número. |
| `GET /canjes` | Administrador | Listar y filtrar canjes. |
| `PATCH /canjes/{id}/estado` | Administrador | Confirmar o cancelar canje. |
| `GET /ws` | Cliente y administrador con sesión | Avisos de pagos y canjes. |

### Rutas añadidas

| Ruta de la API | Acceso | Pantalla o uso |
| --- | --- | --- |
| GET /clientes/{id} | Cliente dueño y administrador | Información de cuenta |
| GET /sucursales/{id} | Cliente y administrador | Información de sucursal |
| POST /graphql | Administrador | Reportes |
| POST /recompensas/recomendar | Cliente | Asistente de recompensas |
| POST /embudo/visitas | Público, limitado por IP | Llegada a portada con referencia |
| POST /embudo/asociar | Cliente del token | Entrada a sesión tras registro |
| POST /mcp | Actor autenticado; permisos en el servicio | Inspector/Claude, herramientas de la parte 7 |

## 4. Los mensajes de pagos

En este corte la API recibe la compra en `POST /compras/solicitudes`, guarda la solicitud y su mensaje en una transacción y responde `202` con `pago_id` y estado `pendiente`. La API calcula el monto bruto con el catálogo del servidor. El cliente genera `solicitud_id` una vez por cada intento de compra y lo conserva si tiene que reenviar la solicitud. El mismo identificador y contenido devuelven el pago ya registrado mientras el cliente y la sucursal sigan activos. Usar ese identificador con otro contenido da `409`. El dueño y el administrador pueden consultar `GET /compras/solicitudes/{id}`.

La cola inicial es la tabla de PostgreSQL `eventos_pago`. Pagos usa su propia base para los cobros y el rol `lealcaf_cola` para comunicarse con la API. Ese rol tiene acceso a la tabla de eventos, sin permisos sobre las tablas de negocio de la API.

### pago_solicitado

Lo publica la API y lo consume el microservicio de Pagos. El JSON se guarda en `eventos_pago.datos` con estos campos.

| Campo | Tipo | Significado |
| --- | --- | --- |
| `version` | entero | Versión del contrato. Valor actual: 1. |
| `event_id` | texto | Identificador único del mensaje. |
| `tipo` | texto | Siempre `pago_solicitado`. |
| `pago_id` | texto | Identificador único de la solicitud, generado en la API. |
| `monto_centavos` | entero | Precio bruto en centavos que calcula la API. |
| `moneda` | texto | `USD`. |
| `cupon` | texto | Código normalizado o vacío. |
| `medio_prueba` | texto | `aprobacion` o `rechazo`. La API traduce las tarjetas de prueba a estos alias. |
| `ocurrido_en` | fecha y hora | RFC 3339 en UTC. |

La cola no lleva el número de tarjeta ni los datos de la cuenta del cliente. La API conserva por separado a qué cliente pertenece el pago.

### pago_aprobado y pago_rechazado

Los publica Pagos y los consume la API principal. El resultado incluye:

| Campo | Tipo | Significado |
| --- | --- | --- |
| `version` | entero | Valor actual: 1. |
| `event_id` | texto | Identificador de resultado único, formado por el prefijo `resultado-` y el `pago_id`. |
| `tipo` | texto | `pago_aprobado` o `pago_rechazado`. |
| `pago_id` | texto | Identificador de la solicitud original. |
| `monto_centavos` | entero | Monto final si se aprobó, o cero si se rechazó. |
| `moneda` | texto | `USD`. |
| `ocurrido_en` | fecha y hora | RFC 3339 en UTC. |
| `motivo_codigo` | texto opcional | Solo en el rechazo. `cupon_invalido` o `tarjeta_rechazada`. |

La clave de idempotencia es `pago_id`, clave primaria de `cobros` en la base de Pagos. La prueba `TestPostgresReintentoDevuelveElMismoCobro` envía dos eventos para esa clave, recupera el primer resultado y confirma una sola fila. La API también verifica la transición desde pendiente para guardar una compra y acreditar una sola vez. Si el pago se rechaza, guarda el motivo y no suma puntos.

## 5. Los avisos del WebSocket

`ws://localhost:8080/ws` usa la sesión del usuario. Después de guardar el resultado, la API avisa solo al cliente dueño de la solicitud. El JSON incluye `tipo` (`pago_aprobado` o `pago_rechazado`), `pago_id` y `estado`. En una aprobación incluye también el `id` de la compra.

El aviso `canje_nuevo` llega al personal administrador cuando se solicita una recompensa. `estado_cambiado` llega al cliente dueño cuando el administrador confirma o cancela su canje. El cliente vuelve a consultar la API para mostrar datos confirmados.

Ampliación autorizada del formato: cuando un rechazo no tiene compra, `id` contiene su `pago_id` de texto. Las compras aprobadas y los canjes mantienen su identificador numérico. Todos los avisos de pago conservan `pago_id`. La lectura Go admite ambos formatos.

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
